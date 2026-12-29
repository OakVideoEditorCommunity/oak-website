package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/yuin/goldmark"
)

//go:embed web releases.json schema.sql
var files embed.FS

// Keep Goldmark's default filtering of raw HTML and unsafe URLs.
func markdown(src string) (template.HTML, error) {
	var out bytes.Buffer
	err := goldmark.Convert([]byte(src), &out)
	return template.HTML(out.String()), err
}

var pages = template.Must(template.New("site").Funcs(template.FuncMap{"markdown": markdown}).ParseFS(files, "web/*.html"))

type object = map[string]any

func respond(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func env(key, fallback string) string {
	if v := os.Getenv("APP__" + key); v != "" {
		return v
	}
	return fallback
}

func repoURL(owner, repo string) string {
	return "https://github.com/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
}

func editorRepoURL() string {
	return repoURL(env("GITHUB__OWNER", "OakVideoEditorCommunity"), "oak-editor")
}

func releaseRepoURL() string {
	return repoURL(env("GITHUB__OWNER", "OakVideoEditorCommunity"), env("GITHUB__REPO", "oak"))
}

func publicURL() string {
	const fallback = "https://www.oakvideoeditor.org"
	raw := strings.TrimSpace(env("SERVER__PUBLIC_URL", fallback))
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fallback
	}
	return strings.TrimRight(u.String(), "/")
}

func routes() http.Handler {
	docsBase := strings.TrimRight(env("DOCS__PUBLIC_URL", "https://docs.oakvideoeditor.org"), "/") + "/"
	m := http.NewServeMux()
	assets, _ := fs.Sub(files, "web/static")
	m.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(assets)))
	m.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) { respond(w, object{"status": "ok", "version": "2.0.0"}) })
	for _, path := range []string{"releases", "releases/{id}", "releases/{id}/download", "stats/downloads", "update/latest"} {
		m.HandleFunc("GET /api/v1/"+path, releaseAPI)
	}
	registerAdmin(m)
	m.HandleFunc("POST /api/v1/bug-reports", submit)
	for _, path := range []string{"docs", "docs/versions", "docs/{lang}/{slug}", "docs/{version}/{lang}/{slug}"} {
		m.HandleFunc("GET /api/v1/"+path, docs)
	}
	for _, base := range []string{"", "/en", "/zh"} {
		m.Handle("GET "+base+"/downloads", http.RedirectHandler(base+"/download", http.StatusMovedPermanently))
		for _, path := range []string{"/{$}", "/download", "/releases/{version}", "/features", "/announcements", "/announcements/{post}", "/admin", "/bug-report", "/docs", "/docs/{rest...}"} {
			m.HandleFunc("GET "+base+path, func(w http.ResponseWriter, r *http.Request) {
				path := strings.TrimPrefix(r.URL.Path, base)
				if strings.HasPrefix(path, "/docs") {
					suffix := strings.TrimLeft(path[5:], "/")
					if suffix == "" && base == "/en" {
						suffix = "en/"
					}
					http.Redirect(w, r, docsBase+suffix, http.StatusMovedPermanently)
					return
				}
				if path == "/features" {
					http.Redirect(w, r, base+"/#features", 302)
					return
				}
				list := catalog.Load().Releases
				var current Release
				if len(list) > 0 {
					current = list[0]
				}
				canonPath := path
				if v := r.PathValue("version"); v != "" {
					found := false
					for _, rel := range list {
						if rel.matches(v) {
							current = rel
							found = true
							break
						}
					}
					if !found {
						http.NotFound(w, r)
						return
					}
					canonPath = "/releases/" + url.PathEscape(current.Tag)
					path = "/download"
				}
				var posts []announcement
				postID := r.PathValue("post")
				if path == "/" || path == "/download" || strings.HasPrefix(path, "/announcements") {
					var err error
					posts, err = readAnnouncements(false, postID, path == "/" || path == "/download")
					if err != nil {
						log.Print("announcements: ", err)
						if strings.HasPrefix(path, "/announcements") {
							http.Error(w, "announcements unavailable", 503)
							return
						}
					}
					if postID != "" {
						if len(posts) == 0 {
							http.NotFound(w, r)
							return
						}
						path = "/announcements"
					}
					for i := range posts {
						posts[i] = posts[i].Local(base == "/en")
					}
					w.Header().Set("Cache-Control", "no-cache")
				}
				alt := "/en"
				siteURL := publicURL()
				zhURL := siteURL + canonPath
				enURL := siteURL + "/en" + canonPath
				canonicalURL := zhURL
				if base == "/en" {
					alt = ""
					canonicalURL = enURL
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				if err := pages.ExecuteTemplate(w, "index.html", object{
					"Posts": posts, "PostID": postID, "DocsBase": docsBase,
					"Shots": []string{"Summit", "Forest", "Sunrise", "Glacier"},
					"EN":    base == "/en", "Base": base, "Alt": alt + strings.TrimPrefix(r.URL.Path, base),
					"Path": path, "Release": current, "List": list,
					"CanonicalURL": canonicalURL, "ZhURL": zhURL, "EnURL": enURL, "OGImage": siteURL + "/static/editor.png",
					"Repo": editorRepoURL(), "ReleaseRepo": releaseRepoURL(),
				}); err != nil {
					log.Print(err)
				}
			})
		}
	}
	return http.NewCrossOriginProtection().Handler(m)
}

func main() {
	setupStorage()
	if len(os.Args) > 1 {
		if len(os.Args) != 3 || os.Args[1] != "init-admin" {
			log.Fatal("usage: oak init-admin USERNAME < password-file")
		}
		if err := initAdmin(os.Args[2], os.Stdin); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := bootstrapCatalog(); err != nil {
		log.Fatal(err)
	}
	addr := env("SERVER__HOST", "127.0.0.1") + ":" + env("SERVER__PORT", "18372")
	log.Print("Oak http://" + addr)
	server := http.Server{Addr: addr, Handler: routes(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 60 * time.Second, WriteTimeout: 90 * time.Second, IdleTimeout: 90 * time.Second}
	log.Fatal(server.ListenAndServe())
}
