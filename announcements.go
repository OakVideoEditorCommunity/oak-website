package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

type announcement struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	TitleEN   string     `json:"titleEN"`
	BodyEN    string     `json:"bodyEN"`
	Published *time.Time `json:"published"`
	Updated   time.Time  `json:"updated"`
	Editor    string     `json:"editor"`
	Revision  int64      `json:"revision"`
}

func (a announcement) Local(en bool) announcement {
	if a.Title == "" || (en && a.TitleEN != "") {
		a.Title, a.Body = a.TitleEN, a.BodyEN
	}
	return a
}

func (a announcement) Date() string {
	return a.Published.In(time.FixedZone("CST", 8*3600)).Format("2006-01-02")
}

var announcementMu sync.Mutex
var errConflict = errors.New("announcement changed")

func readAnnouncements(admin bool, id string, latest bool) ([]announcement, error) {
	list := []announcement{}
	if db != nil {
		// Headlines and archive rows do not need the Markdown bodies.
		q := "SELECT id,title,body,title_en,body_en,published_at,updated_at,editor,revision FROM announcements"
		if !admin && id == "" {
			q = "SELECT id,title,'',title_en,'',published_at,updated_at,'',revision FROM announcements"
		}
		var args []any
		if admin {
			q += " ORDER BY updated_at DESC"
		} else {
			q += " WHERE published_at IS NOT NULL"
			if id != "" {
				q += " AND id::text=$1"
				args = append(args, id)
			}
			q += " ORDER BY published_at DESC"
			if latest {
				q += " LIMIT 1"
			}
		}
		rows, err := db.Query(q, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var a announcement
			if err := rows.Scan(&a.ID, &a.Title, &a.Body, &a.TitleEN, &a.BodyEN, &a.Published, &a.Updated, &a.Editor, &a.Revision); err != nil {
				return nil, err
			}
			list = append(list, a)
		}
		return list, rows.Err()
	}
	raw, err := os.ReadFile(filepath.Join(directory(), "announcements.json"))
	if errors.Is(err, os.ErrNotExist) {
		return list, nil
	}
	if err != nil {
		return nil, err
	}
	var all []announcement
	if err = json.Unmarshal(raw, &all); err != nil {
		return nil, err
	}
	for _, a := range all {
		if admin || (a.Published != nil && (id == "" || a.ID == id)) {
			list = append(list, a)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if admin {
			return list[i].Updated.After(list[j].Updated)
		}
		return list[i].Published.After(*list[j].Published)
	})
	if latest && len(list) > 1 {
		list = list[:1]
	}
	return list, nil
}

// A revision check prevents one administrator from silently overwriting another.
func saveAnnouncement(a *announcement, publish bool) error {
	create := a.ID == ""
	if create {
		a.ID = uuid.NewString()
		a.Revision = 0
	}
	a.Updated = time.Now().UTC()
	a.Published = nil
	if publish {
		a.Published = &a.Updated
	}
	a.Revision++
	if db != nil {
		q := `INSERT INTO announcements(id,title,body,title_en,body_en,published_at,updated_at,editor,revision)
      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING published_at`
		if !create {
			q = `UPDATE announcements SET title=$2,body=$3,title_en=$4,body_en=$5,
      published_at=CASE WHEN $6::timestamptz IS NULL THEN NULL ELSE coalesce(published_at,$6) END,
      updated_at=$7,editor=$8,revision=$9 WHERE id=$1 AND revision=$9-1 RETURNING published_at`
		}
		err := db.QueryRow(q, a.ID, a.Title, a.Body, a.TitleEN, a.BodyEN, a.Published, a.Updated, a.Editor, a.Revision).Scan(&a.Published)
		if errors.Is(err, sql.ErrNoRows) {
			return errConflict
		}
		return err
	}
	announcementMu.Lock()
	defer announcementMu.Unlock()
	list, err := readAnnouncements(true, "", false)
	if err != nil {
		return err
	}
	if create {
		list = append(list, *a)
	} else {
		found := false
		for i, old := range list {
			if old.ID != a.ID {
				continue
			}
			if old.Revision != a.Revision-1 {
				return errConflict
			}
			if publish && old.Published != nil {
				a.Published = old.Published
			}
			list[i] = *a
			found = true
			break
		}
		if !found {
			return errConflict
		}
	}
	raw, err := json.Marshal(list)
	if err != nil {
		return err
	}
	return privateWrite("announcements.json", raw)
}

func manageAnnouncements(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		list, err := readAnnouncements(true, "", false)
		if err != nil {
			http.Error(w, "announcement storage unavailable", 503)
			return
		}
		respond(w, list)
		return
	}
	var req struct {
		announcement
		Action string `json:"action"`
	}
	dec := json.NewDecoder(r.Body)
	if dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF {
		http.Error(w, "invalid request", 400)
		return
	}
	a := req.announcement
	if req.Action == "preview" {
		html, err := markdown(a.Body)
		if err != nil {
			http.Error(w, "invalid Markdown", 400)
			return
		}
		respond(w, object{"html": html})
		return
	}
	a.Title, a.Body = strings.TrimSpace(a.Title), strings.TrimSpace(a.Body)
	a.TitleEN, a.BodyEN = strings.TrimSpace(a.TitleEN), strings.TrimSpace(a.BodyEN)
	if (req.Action != "draft" && req.Action != "publish") || (a.ID != "" && (uuid.Validate(a.ID) != nil || a.Revision < 1)) ||
		(a.Title == "" && a.TitleEN == "") || (a.Title == "") != (a.Body == "") || (a.TitleEN == "") != (a.BodyEN == "") ||
		utf8.RuneCountInString(a.Title) > 160 || utf8.RuneCountInString(a.TitleEN) > 160 || utf8.RuneCountInString(a.Body) > 30000 || utf8.RuneCountInString(a.BodyEN) > 30000 {
		http.Error(w, "invalid announcement", 400)
		return
	}
	a.Editor = r.PathValue("actor")
	if err := saveAnnouncement(&a, req.Action == "publish"); err != nil {
		if errors.Is(err, errConflict) {
			http.Error(w, "conflict", 409)
			return
		}
		http.Error(w, "announcement storage unavailable", 503)
		return
	}
	respond(w, a)
}
