package main

import (
	"context"
	"crypto/subtle"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/smtp"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

func admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := env("ADMIN__TOKEN", "")
		w.Header().Set("Cache-Control", "no-store")
		if token == "" || token == "change-me-in-production" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			http.Error(w, "unauthorized", 401)
			return
		}
		next(w, r)
	}
}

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

func submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 21<<20)
	if r.ParseMultipartForm(2<<20) != nil {
		http.Error(w, "invalid form or request too large", 400)
		return
	}
	defer r.MultipartForm.RemoveAll()
	id := uuid.NewString()
	data := object{"id": id, "created_at": time.Now().UTC()}
	for _, name := range []string{"title", "version", "content", "email"} {
		v := strings.TrimSpace(r.PostFormValue(name))
		tooLong := utf8.RuneCountInString(v) > 255
		if name == "content" {
			tooLong = len(v) > 65536
		}
		if tooLong || v == "" && name != "email" {
			http.Error(w, "invalid "+name, 400)
			return
		}
		if name == "version" {
			name = "app_version"
		}
		data[name] = v
	}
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
		_, err = db.ExecContext(r.Context(), `INSERT INTO bug_reports(id,title,app_version,content,email,screenshot_key,screenshot_filename,log_key,log_filename) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, id, data["title"], data["app_version"], data["content"], data["email"], data["screenshot_key"], data["screenshot_filename"], data["log_key"], data["log_filename"])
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
				if store != nil {
					if u, err := signed(key, name); err == nil {
						link = u
					}
				}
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
			if u, err := signed(key.String, filename); err == nil {
				http.Redirect(w, r, u, 302)
				return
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
	from, to := env("SMTP__FROM", user), env("SMTP__REPORT_RECIPIENT", "report@oakvideoeditor.org")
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
	fmt.Fprintf(writer, "From: %s\r\nTo: %s\r\nSubject: Oak report %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s (%s)\r\n%s\r\n%s\r\n", from, to, item["id"], item["title"], item["app_version"], item["email"], item["content"])
	for _, k := range []string{"screenshot", "log"} {
		if item[k+"_key"] != nil {
			fmt.Fprintf(writer, "%s/api/v1/bug-reports/%s/files/%s\r\n", env("SERVER__PUBLIC_URL", ""), item["id"], k)
		}
	}
	return writer.Close()
}
