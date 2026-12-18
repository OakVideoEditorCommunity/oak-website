package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func site(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("APP__DATA_DIR", t.TempDir())
	t.Setenv("APP__ADMIN__TOKEN", "test-only")
	t.Setenv("APP__SMTP__HOST", "")
	data, err := files.ReadFile("releases.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = publish(data); err != nil {
		t.Fatal(err)
	}
	return routes()
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

func TestPages(t *testing.T) {
	h := site(t)
	for path, want := range map[string]string{"/": "项目介绍", "/en/": "Development roadmap", "/zh/download": "下载 Oak", "/en/bug-report": "Report a bug", "/admin": "Oak Admin", "/static/site.css": "--mint", "/api/v1/health": "ok"} {
		w := get(h, path)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d missing %q", path, w.Code, want)
		}
	}
	if w := get(h, "/zh/docs/zh/setup"); w.Header().Get("Location") != "https://docs.oakvideoeditor.org/zh/setup" {
		t.Fatal(w.Header())
	}
	if get(h, "/releases/missing").Code != 404 {
		t.Fatal("unknown release")
	}
	notes, err := markdown("<script>alert(1)</script>")
	if err != nil || strings.Contains(string(notes), "<script>") {
		t.Fatal("raw html")
	}
}

func TestReleases(t *testing.T) {
	h := site(t)
	list := catalog.Load()
	if err := publish([]byte("[]")); err == nil || catalog.Load() != list {
		t.Fatal("lost fallback")
	}
	rel := list.Releases[0]
	for _, a := range rel.Assets {
		if strings.Contains(a.Filename, "debug") {
			t.Error(a.Filename)
		}
		w := get(h, "/api/v1/releases/"+rel.ID+"/download?asset_id="+a.ID+"&platform=invalid")
		if w.Code != 302 || w.Header().Get("Location") != a.URL {
			t.Error(a.Filename)
		}
	}
	if get(h, "/api/v1/releases/latest/download?platform=linux&arch=arm64").Code != 302 {
		t.Error("linux arm64")
	}
	if get(h, "/api/v1/releases/latest/download?platform=unknown").Code != 404 {
		t.Error("unsupported package")
	}
	w := get(h, "/api/v1/update/latest?platform=windows")
	var result struct {
		Link string `json:"download_url"`
	}
	if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Link == "" || get(h, result.Link).Code != 302 {
		t.Fatal(w.Body)
	}
}

func checkReports(t *testing.T, h http.Handler) {
	t.Helper()
	if get(h, "/api/admin/bug-reports").Code != 401 {
		t.Error("admin access")
	}
	for _, kind := range []string{"screenshot", "log"} {
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		form.WriteField("title", "test issue")
		form.WriteField("version", "alpha")
		form.WriteField("content", "steps")
		f, _ := form.CreateFormFile(kind, "example.txt")
		f.Write([]byte("sample log"))
		form.Close()
		req := httptest.NewRequest("POST", "/api/v1/bug-reports", &body)
		req.Header.Set("Content-Type", form.FormDataContentType())
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if kind == "screenshot" {
			if w.Code != 400 {
				t.Fatal("invalid screenshot")
			}
			continue
		}
		var res struct{ ID string }
		if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &res) != nil {
			t.Fatal(w.Code, w.Body)
		}
		if get(h, "/api/v1/bug-reports/"+res.ID+"/files/log").Body.String() != "sample log" {
			t.Fatal("log mismatch")
		}
		req = httptest.NewRequest("GET", "/api/admin/bug-reports", nil)
		req.Header.Set("Authorization", "Bearer test-only")
		w = httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if !strings.Contains(w.Body.String(), res.ID) {
			t.Fatal(w.Body)
		}
	}
}

func TestReports(t *testing.T) { checkReports(t, site(t)) }

func TestPostgres(t *testing.T) {
	dsn := os.Getenv("OAK_TEST_DATABASE")
	if dsn == "" {
		t.Skip("requires disposable database")
	}
	t.Setenv("APP__DATABASE__URL", dsn)
	t.Setenv("APP__R2__ENDPOINT_URL", "")
	setupStorage()
	defer func() { db.Close(); db = nil }()
	h := site(t)
	first := catalog.Load().Releases[0].ID
	site(t)
	if first != catalog.Load().Releases[0].ID {
		t.Error("changed release id")
	}
	w := get(h, "/api/v1/releases/latest/download?platform=windows")
	if w.Code != 302 || strings.Contains(get(h, "/api/v1/stats/downloads").Body.String(), `"total":0`) {
		t.Error("missing download")
	}
	checkReports(t, h)
}

func TestDocs(t *testing.T) {
	h := site(t)
	dir := t.TempDir()
	t.Setenv("APP__DOCS__HTML_DIR", dir)
	os.MkdirAll(filepath.Join(dir, "v1/en"), 0700)
	os.WriteFile(filepath.Join(dir, "versions.json"), []byte(`{"versions":["v1"]}`), 0600)
	os.WriteFile(filepath.Join(dir, "v1/en/start.html"), []byte("<main><h1>Start</h1></main>"), 0600)
	for _, path := range []string{"/api/v1/docs", "/api/v1/docs/v1/en/start", "/api/v1/docs/en/start"} {
		if !strings.Contains(get(h, path).Body.String(), "Start") {
			t.Error(path)
		}
	}
}

func TestDesktopUpdateContract(t *testing.T) {
	h := site(t)
	if get(h, "/downloads").Header().Get("Location") != "/download" {
		t.Error("desktop download link")
	}
	w := get(h, "/api/v1/update/latest")
	var response object
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"version", "notes", "tag_name", "download_url", "published_at"} {
		if _, ok := response[key].(string); !ok {
			t.Errorf("Oak expects %s to be a string", key)
		}
	}
}
