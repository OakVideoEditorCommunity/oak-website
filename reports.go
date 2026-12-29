package main

import (
	"context"

	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

func directory() string { return env("DATA_DIR", "data") }

func sanitizeFilename(name, fallback string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	base := filepath.Base(normalized)
	if base == "" || base == "." || base == ".." || base == "/" || base == string(filepath.Separator) {
		return fallback
	}
	if utf8.RuneCountInString(base) <= 255 {
		return base
	}
	ext := filepath.Ext(base)
	extRunes := []rune(ext)
	if len(extRunes) > 32 {
		extRunes = nil
	}
	stem := []rune(strings.TrimSuffix(base, string(extRunes)))
	maxStem := 255 - len(extRunes)
	if len(stem) > maxStem {
		stem = stem[:maxStem]
	}
	return string(stem) + string(extRunes)
}

func parseReportTime(v any) time.Time {
	s, _ := v.(string)
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

var reportVersion = regexp.MustCompile(`(?i)^(?:oak(?: video editor)? +)?(?:v?[0-9]+\.[0-9]+(?:\.[0-9]+)*(?:[-+ .][a-z0-9_.+ -]+)?|[a-f0-9]{7,40})$`)
var otherContact = regexp.MustCompile(`^[^\s:：]{1,40}[\s:：]+[^\s:：]{2,}.*$`)

func validEmail(value string) bool {
	addr, err := mail.ParseAddress(value)
	if err != nil || addr.Address != value {
		return false
	}
	_, host, _ := strings.Cut(value, "@")
	return strings.Contains(host, ".")
}

func reportFields(r *http.Request) (object, string) {
	data := object{}
	for _, name := range []string{"title", "version", "os", "cpu", "gpu", "ram", "steps", "expected", "content", "email", "contact"} {
		v := strings.TrimSpace(r.PostFormValue(name))
		n := utf8.RuneCountInString(v)
		if !utf8.ValidString(v) || strings.ContainsRune(v, 0) {
			return nil, name
		}
		if name == "steps" || name == "content" || name == "expected" {
			if len(v) > 65536 || n == 0 {
				return nil, name
			}
		} else if n > 255 || strings.ContainsAny(v, "\r\n") {
			return nil, name
		}
		switch name {
		case "email":
			if v != "" && !validEmail(v) {
				return nil, name
			}
		case "contact":
			if (v == "" && data["email"] == "") || (v != "" && !otherContact.MatchString(v)) {
				return nil, name
			}
		case "version":
			if !reportVersion.MatchString(v) {
				return nil, name
			}
			name = "app_version"
		case "ram":
			gb, err := strconv.ParseFloat(v, 64)
			if err != nil || !(gb > 0 && gb <= 1048576) {
				return nil, name
			}
		case "steps":
			if n < 5 {
				return nil, name
			}
		case "content":
			if n < 6 {
				return nil, name
			}
		default:
			if n < 2 {
				return nil, name
			}
		}
		data[name] = v
	}
	return data, ""
}

func submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 21<<20)
	if r.ParseMultipartForm(2<<20) != nil {
		http.Error(w, "invalid form or request too large", 400)
		return
	}
	defer r.MultipartForm.RemoveAll()
	data, field := reportFields(r)
	if field != "" {
		http.Error(w, "invalid "+field, 400)
		return
	}
	id := uuid.NewString()
	data["id"], data["created_at"] = id, time.Now().UTC()
	dir := filepath.Join(directory(), id)
	committed := false
	defer func() {
		if !committed {
			if store == nil {
				os.RemoveAll(dir)
			} else {
				for _, kind := range []string{"screenshot", "log"} {
					if key, ok := data[kind+"_key"].(string); ok {
						store.RemoveObject(context.Background(), bucket, key, minio.RemoveObjectOptions{})
					}
				}
			}
		}
	}()
	if store == nil {
		if err := os.MkdirAll(dir, 0700); err != nil {
			http.Error(w, "storage unavailable", 503)
			return
		}
	}
	for _, kind := range []string{"screenshot", "log"} {
		f, h, err := r.FormFile(kind)
		if err == http.ErrMissingFile {
			continue
		}
		if err != nil {
			http.Error(w, "invalid file", 400)
			return
		}
		defer f.Close()
		if h.Size > 10<<20 {
			http.Error(w, "file exceeds 10 MB", 413)
			return
		}
		if kind == "screenshot" {
			head, _ := io.ReadAll(io.LimitReader(f, 512))
			if !strings.HasPrefix(http.DetectContentType(head), "image/") {
				http.Error(w, "invalid image", 400)
				return
			}
			f.Seek(0, 0)
		}
		key := "bug-reports/" + id + "/" + kind
		if store != nil {
			_, err = store.PutObject(r.Context(), bucket, key, f, h.Size, minio.PutObjectOptions{})
		} else {
			var dst *os.File
			dst, err = os.OpenFile(filepath.Join(dir, kind), os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
			if err == nil {
				_, err = io.Copy(dst, f)
				dst.Close()
			}
		}
		if err != nil {
			http.Error(w, "upload failed", 503)
			return
		}
		data[kind+"_filename"] = sanitizeFilename(h.Filename, kind)
		data[kind+"_key"] = key
	}
	var err error
	if db == nil {
		raw, _ := json.Marshal(data)
		err = os.WriteFile(filepath.Join(dir, "report.json"), raw, 0600)
	} else {
		_, err = db.ExecContext(r.Context(), `INSERT INTO bug_reports(id,title,app_version,content,email,screenshot_key,screenshot_filename,log_key,log_filename,
 contact,os,cpu,gpu,ram,steps,expected) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`, id, data["title"], data["app_version"], data["content"], data["email"], data["screenshot_key"], data["screenshot_filename"], data["log_key"], data["log_filename"], data["contact"], data["os"], data["cpu"], data["gpu"], data["ram"], data["steps"], data["expected"])
	}
	if err != nil {
		http.Error(w, "save failed", 503)
		return
	}
	committed = true
	if env("SMTP__HOST", "") != "" {
		go func() {
			if err := notify(data); err != nil {
				log.Print("notification: ", err)
			}
		}()
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	respond(w, object{"id": id, "message": "ok"})
}

func reports(w http.ResponseWriter, r *http.Request) {
	items := []object{}
	if db != nil {
		rows, err := db.QueryContext(r.Context(), "SELECT row_to_json(b) FROM bug_reports b ORDER BY created_at DESC")
		if err != nil {
			http.Error(w, "database unavailable", 503)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var raw []byte
			var item object
			if rows.Scan(&raw) == nil && json.Unmarshal(raw, &item) == nil {
				items = append(items, item)
			}
		}
	} else {
		dirs, _ := os.ReadDir(directory())
		for _, d := range dirs {
			raw, err := os.ReadFile(filepath.Join(directory(), d.Name(), "report.json"))
			var item object
			if err == nil && json.Unmarshal(raw, &item) == nil {
				items = append(items, item)
			}
		}
		sort.SliceStable(items, func(i, j int) bool {
			return parseReportTime(items[i]["created_at"]).After(parseReportTime(items[j]["created_at"]))
		})
	}
	for _, item := range items {
		for _, k := range []string{"screenshot", "log"} {
			if key, ok := item[k+"_key"].(string); ok && key != "" {
				name, _ := item[k+"_filename"].(string)
				if name == "" {
					name = k
				}
				link := fmt.Sprintf("/api/v1/bug-reports/%s/files/%s", item["id"], k)
				item[k+"_url"] = link
				item[k+"_filename"] = name
			}
			delete(item, k+"_key")
		}
	}
	respond(w, object{"reports": items})
}

func attachment(w http.ResponseWriter, r *http.Request) {
	id, kind := r.PathValue("id"), r.PathValue("kind")
	if uuid.Validate(id) != nil || len(id) != 36 || kind != "log" && kind != "screenshot" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "private, no-store")
	if store != nil {
		var key, name sql.NullString
		if db.QueryRowContext(r.Context(), "SELECT "+kind+"_key,"+kind+"_filename FROM bug_reports WHERE id=$1", id).Scan(&key, &name) == nil && key.Valid && key.String != "" {
			filename := name.String
			if filename == "" {
				filename = kind
			}
			obj, err := store.GetObject(r.Context(), bucket, key.String, minio.GetObjectOptions{})
			if err == nil {
				defer obj.Close()
				if _, err = obj.Stat(); err == nil {
					w.Header().Set("Content-Type", "application/octet-stream")
					w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filename}))
					io.Copy(w, obj)
					return
				}
			}
		}
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment")
	http.ServeFile(w, r, filepath.Join(directory(), id, kind))
}

func notify(item object) error {
	host, port := env("SMTP__HOST", ""), env("SMTP__PORT", "465")
	addr := net.JoinHostPort(host, port)
	user := env("SMTP__USERNAME", "")
	from, to := env("SMTP__FROM", user), env("SMTP__REPORT_RECIPIENT", "report@lists.oakvideoeditor.org")
	cfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(30 * time.Second))
	if port == "465" {
		conn = tls.Client(conn, cfg)
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Close()
	if port != "465" {
		if err = c.StartTLS(cfg); err != nil {
			return err
		}
	}
	if user != "" {
		if err = c.Auth(smtp.PlainAuth("", user, env("SMTP__PASSWORD", ""), host)); err != nil {
			return err
		}
	}
	if err = c.Mail(from); err != nil {
		return err
	}
	if err = c.Rcpt(to); err != nil {
		return err
	}
	writer, err := c.Data()
	if err != nil {
		return err
	}
	// Notification recipients may be a mailing list. Keep personal details in the admin console.
	fmt.Fprintf(writer, "From: %s\r\nTo: %s\r\nSubject: Oak report %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nOak %s\r\n%s/admin#feedback\r\n", from, to, item["id"], item["app_version"], publicURL())
	return writer.Close()
}
