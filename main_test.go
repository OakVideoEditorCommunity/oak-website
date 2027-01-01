package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

func site(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("APP__DATA_DIR", t.TempDir())
	t.Setenv("APP__DOCS__PUBLIC_URL", "")
	t.Setenv("APP__SMTP__HOST", "")
	t.Setenv("APP__SERVER__PUBLIC_URL", "")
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
	for _, base := range []string{"/en", "/zh"} {
		w := get(h, base)
		if w.Code != http.StatusTemporaryRedirect || w.Header().Get("Location") != base+"/" {
			t.Errorf("%s: got %d -> %q", base, w.Code, w.Header().Get("Location"))
		}
	}
	home := get(h, "/").Body.String()
	for _, want := range []string{
		"https://github.com/OakVideoEditorCommunity/oak-editor",
		"https://github.com/OakVideoEditorCommunity/oak-editor/blob/main/CONTRIBUTING.md",
		`<img src="/static/editor.png"`,
		`href="mailto:dev@lists.oakvideoeditor.org"`,
		`<span>dev@lists.oakvideoeditor.org</span>`,
		`href="https://t.me/oakvideoeditor"`,
		`href="https://www.facebook.com/groups/oakvideoeditor/"`,
		`<link rel="canonical" href="https://www.oakvideoeditor.org/">`,
		`<link rel="alternate" hreflang="zh-CN" href="https://www.oakvideoeditor.org/">`,
		`<link rel="alternate" hreflang="en" href="https://www.oakvideoeditor.org/en/">`,
		`<link rel="alternate" hreflang="x-default" href="https://www.oakvideoeditor.org/">`,
		`<meta property="og:image" content="https://www.oakvideoeditor.org/static/editor.png">`,
	} {
		if !strings.Contains(home, want) {
			t.Errorf("home missing %q", want)
		}
	}
	if strings.Contains(home, `content="noindex"`) {
		t.Error("home should not be noindex")
	}
	enHome := get(h, "/en/").Body.String()
	for _, want := range []string{
		`<link rel="canonical" href="https://www.oakvideoeditor.org/en/">`,
		`<link rel="alternate" hreflang="zh-CN" href="https://www.oakvideoeditor.org/">`,
		`<link rel="alternate" hreflang="en" href="https://www.oakvideoeditor.org/en/">`,
	} {
		if !strings.Contains(enHome, want) {
			t.Errorf("en home missing %q", want)
		}
	}
	download := get(h, "/download").Body.String()
	for _, want := range []string{
		"https://github.com/OakVideoEditorCommunity/oak-editor/releases/tag/",
		`data-platform="windows"`,
		`data-arch="x86_64"`,
		`data-asset-id="`,
		`<span class="tag arch">x86_64</span>`,
		`<span class="tag arch">ARM64</span>`,
		`<span class="tag ext">.exe</span>`,
		`<span class="tag ext">.dmg</span>`,
		`<span class="tag ext">.pkg.tar.zst</span>`,
		`<link rel="alternate" hreflang="en" href="https://www.oakvideoeditor.org/en/download">`,
		`<meta property="og:image" content="https://www.oakvideoeditor.org/static/editor.png">`,
	} {
		if !strings.Contains(download, want) {
			t.Errorf("download page missing %q", want)
		}
	}
	relTag := catalog.Load().Releases[0].Tag
	relPage := get(h, "/en/releases/"+relTag).Body.String()
	for _, want := range []string{
		`<link rel="canonical" href="https://www.oakvideoeditor.org/en/releases/` + relTag + `">`,
		`<link rel="alternate" hreflang="zh-CN" href="https://www.oakvideoeditor.org/releases/` + relTag + `">`,
		`<link rel="alternate" hreflang="en" href="https://www.oakvideoeditor.org/en/releases/` + relTag + `">`,
	} {
		if !strings.Contains(relPage, want) {
			t.Errorf("release page missing %q", want)
		}
	}
	adminHTML := get(h, "/admin").Body.String()
	if strings.Contains(adminHTML, `name="token"`) || strings.Contains(adminHTML, `id="admin-token"`) || !strings.Contains(adminHTML, `id="signin"`) || !strings.Contains(adminHTML, `method="post"`) || !strings.Contains(adminHTML, `<meta name="robots" content="noindex">`) {
		t.Error("unsafe admin form or missing noindex")
	}
	if strings.Contains(adminHTML, `hreflang=`) || strings.Contains(adminHTML, `og:image`) {
		t.Error("admin page should not expose public SEO tags")
	}
	reportHTML := get(h, "/bug-report").Body.String()
	for _, want := range []string{`method="post"`, `action="/api/v1/bug-reports"`, `enctype="multipart/form-data"`, `maxlength="255"`, `<meta name="robots" content="noindex">`} {
		if !strings.Contains(reportHTML, want) {
			t.Errorf("bug-report form missing %q", want)
		}
	}
	if strings.Contains(reportHTML, `hreflang=`) || strings.Contains(reportHTML, `og:image`) {
		t.Error("bug-report page should not expose public SEO tags")
	}
	if get(h, "/releases/missing").Code != 404 {
		t.Fatal("unknown release")
	}
	notes, err := markdown("<script>alert(1)</script>")
	if err != nil || strings.Contains(string(notes), "<script>") {
		t.Fatal("raw html")
	}
}

func TestAssetHelpers(t *testing.T) {
	cases := []struct {
		asset Asset
		arch  string
		ext   string
	}{
		{Asset{Arch: "arm64", Filename: "Oak-macOS-arm64.dmg"}, "ARM64", ".dmg"},
		{Asset{Arch: "x86_64", Filename: "oak-editor_0.5.2_x86_64.AppImage"}, "x86_64", ".AppImage"},
		{Asset{Arch: "x86_64", Filename: "oak-editor-0.5.2-1-x86_64.pkg.tar.zst"}, "x86_64", ".pkg.tar.zst"},
		{Asset{Arch: "", Filename: "oak-editor_0.5.2_x64-setup.exe"}, "", ".exe"},
		{Asset{Arch: "", Filename: "readme.txt"}, "", ""},
	}
	for _, tc := range cases {
		if got := tc.asset.ArchLabel(); got != tc.arch {
			t.Errorf("ArchLabel(%q) = %q, want %q", tc.asset.Arch, got, tc.arch)
		}
		if got := tc.asset.Ext(); got != tc.ext {
			t.Errorf("Ext(%q) = %q, want %q", tc.asset.Filename, got, tc.ext)
		}
	}
}

func TestPublicURL(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"", "https://www.oakvideoeditor.org"},
		{"https://oak.example.org/", "https://oak.example.org"},
		{"http://localhost:8080/oak/", "http://localhost:8080/oak"},
		{"javascript:alert(1)", "https://www.oakvideoeditor.org"},
		{"https://user:pass@oak.example.org", "https://www.oakvideoeditor.org"},
		{"https://oak.example.org/?a=1", "https://www.oakvideoeditor.org"},
		{"https://oak.example.org/#frag", "https://www.oakvideoeditor.org"},
	} {
		t.Setenv("APP__SERVER__PUBLIC_URL", tc.raw)
		if got := publicURL(); got != tc.want {
			t.Errorf("publicURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestIcons(t *testing.T) {
	svg, err := files.ReadFile("web/static/icons.svg")
	if err != nil {
		t.Fatal(err)
	}
	symRe := regexp.MustCompile(`id="([^"]+)"`)
	symbols := map[string]bool{}
	for _, m := range symRe.FindAllStringSubmatch(string(svg), -1) {
		symbols[m[1]] = true
	}
	refRe := regexp.MustCompile(`template "i" "([^"]+)"`)
	required := map[string]bool{}
	for _, name := range []string{"web/index.html", "web/intro.html", "web/ai.html", "web/webadmin.html"} {
		raw, err := files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range refRe.FindAllStringSubmatch(string(raw), -1) {
			required[m[1]] = true
		}
	}
	for icon := range required {
		if !symbols[icon] {
			t.Errorf("missing icon symbol %q in web/static/icons.svg", icon)
		}
	}
}

func TestRefreshValidation(t *testing.T) {
	site(t)
	data, err := files.ReadFile("releases.json")
	if err != nil {
		t.Fatal(err)
	}
	altPayload := []byte(`[{"tag_name":"v0.9.9-test","body":"new","published_at":"2026-12-20T00:00:00Z","assets":[{"name":"oak-0.9.9-setup.exe","size":123,"browser_download_url":"https://github.com/OakVideoEditorCommunity/oak/releases/download/v0.9.9-test/oak-0.9.9-setup.exe"}]}]`)
	altSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(altPayload)
	}))
	defer altSrv.Close()
	prev := githubAPIBase
	defer func() { githubAPIBase = prev }()

	githubAPIBase = altSrv.URL
	before := catalog.Load()
	if _, err := refresh("v9.9.9-missing", true); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected missing tag error, got %v", err)
	}
	if catalog.Load() != before {
		t.Fatal("missing tag mutated catalog")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	}))
	defer srv.Close()
	githubAPIBase = srv.URL
	tag := before.Releases[0].Tag
	msg, err := refresh(tag, true)
	if err != nil || !strings.Contains(msg, "R2 mirror disabled") {
		t.Fatalf("unexpected mirror-disabled result: msg=%q err=%v", msg, err)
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
		form.WriteField("version", "v0.6.2")
		writeEnvironment(form)
		form.WriteField("contact", "Telegram: @oak_test")
		form.WriteField("content", "Playback stalls for 2 seconds")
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
		path := "/api/v1/bug-reports/" + res.ID + "/files/log"
		if get(h, path).Code != 401 {
			t.Fatal("unauthenticated attachment")
		}
		if adminRequestTest(h, adminCookie(t, h), path, "").Body.String() != "sample log" {
			t.Fatal("log mismatch")
		}
		req = httptest.NewRequest("GET", "/api/admin/bug-reports", nil)
		req.AddCookie(adminCookie(t, h))
		w = httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if !strings.Contains(w.Body.String(), res.ID) || !strings.Contains(w.Body.String(), "Telegram: @oak_test") || !strings.Contains(w.Body.String(), "RTX 4060") {
			t.Fatal(w.Body)
		}
	}
}

func TestReports(t *testing.T) { checkReports(t, site(t)) }

func writeEnvironment(form *multipart.Writer) {
	for k, v := range map[string]string{"os": "Windows 11", "cpu": "Ryzen 5600", "gpu": "RTX 4060", "ram": "16", "steps": "Play a 4K video", "expected": "Smooth playback"} {
		form.WriteField(k, v)
	}
}

func postReport(t *testing.T, h http.Handler, title, version, content, email, logName string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	form.WriteField("title", title)
	form.WriteField("version", version)
	form.WriteField("content", content)
	writeEnvironment(form)
	if email != "" {
		form.WriteField("email", email)
	}
	if logName != "" {
		f, _ := form.CreateFormFile("log", logName)
		f.Write([]byte("sample log"))
	}
	form.Close()
	req := httptest.NewRequest("POST", "/api/v1/bug-reports", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestReportValidationAndSorting(t *testing.T) {
	h := site(t)
	if w := postReport(t, h, strings.Repeat("a", 256), "0.5.2", "playback freezes", "test@example.org", ""); w.Code != 400 {
		t.Errorf("long title: got %d", w.Code)
	}
	if w := postReport(t, h, "ok", strings.Repeat("a", 256), "playback freezes", "test@example.org", ""); w.Code != 400 {
		t.Errorf("long version: got %d", w.Code)
	}
	if w := postReport(t, h, "ok", "0.5.2", "playback freezes", strings.Repeat("a", 250)+"@example.com", ""); w.Code != 400 {
		t.Errorf("long email: got %d", w.Code)
	}
	if sanitizeFilename(`..\..\evil.log`, "log") != "evil.log" || sanitizeFilename("", "log") != "log" {
		t.Error("sanitizeFilename")
	}

	w1 := postReport(t, h, strings.Repeat("中", 255), "0.5.2", "older issue", "test@example.org", strings.Repeat("x", 300)+".log")
	if w1.Code != 201 {
		t.Fatalf("first valid report: %d %s", w1.Code, w1.Body.String())
	}
	var r1 struct{ ID string }
	if err := json.Unmarshal(w1.Body.Bytes(), &r1); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	w2 := postReport(t, h, "newer report", "v0.6.2", "newer issue", "test@example.org", "")
	if w2.Code != 201 {
		t.Fatalf("second valid report: %d %s", w2.Code, w2.Body.String())
	}
	var r2 struct{ ID string }
	if err := json.Unmarshal(w2.Body.Bytes(), &r2); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest("GET", "/api/admin/bug-reports", nil)
	req.AddCookie(adminCookie(t, h))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var list struct {
		Reports []map[string]any `json:"reports"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &list) != nil || len(list.Reports) < 2 {
		t.Fatalf("list reports: %d %s", w.Code, w.Body.String())
	}
	if list.Reports[0]["id"] != r2.ID || list.Reports[1]["id"] != r1.ID {
		t.Errorf("reports not sorted newest-first: %v, %v", list.Reports[0]["id"], list.Reports[1]["id"])
	}
	fn, _ := list.Reports[1]["log_filename"].(string)
	if utf8.RuneCountInString(fn) > 255 || !strings.HasSuffix(fn, ".log") {
		t.Errorf("unsanitized filename: %q", fn)
	}
}

func TestPostgres(t *testing.T) {
	dsn := os.Getenv("OAK_TEST_DATABASE")
	if dsn == "" {
		t.Skip("requires disposable database")
	}
	// Keep repeat runs independent, including the initial administrator.
	setup, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer setup.Close()
	schema := "oak_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err = setup.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	defer setup.Exec("DROP SCHEMA " + schema + " CASCADE")
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		u, err := url.Parse(dsn)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		q.Set("search_path", schema)
		u.RawQuery = q.Encode()
		dsn = u.String()
	} else {
		dsn += " search_path=" + schema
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
	var totals struct {
		PerRelease map[string]int64 `json:"per_release"`
	}
	if err := json.Unmarshal(get(h, "/api/v1/stats/downloads").Body.Bytes(), &totals); err != nil || totals.PerRelease[first] != 1 {
		t.Fatalf("release total missing: %+v, %v", totals, err)
	}
	if _, err := db.Exec("UPDATE releases SET release_notes='db-newer-notes',version='Oak Preview',is_prerelease=false WHERE id=$1", first); err != nil {
		t.Fatal(err)
	}
	if err := bootstrapCatalog(); err != nil {
		t.Fatal(err)
	}
	foundNotes := false
	for _, rel := range catalog.Load().Releases {
		if rel.ID == first {
			if rel.Notes == "db-newer-notes" && rel.Version == strings.TrimPrefix(rel.Tag, "v") && rel.Pre == strings.Contains(rel.Tag, "-") {
				foundNotes = true
			}
		}
	}
	if !foundNotes {
		t.Error("bootstrapCatalog overwrote database release notes or failed to normalize version/prerelease")
	}

	asset := catalog.Load().Releases[0].Assets[0]
	if _, err := db.Exec("UPDATE release_assets SET r2_key='releases/old/key' WHERE id=$1", asset.ID); err != nil {
		t.Fatal(err)
	}
	data, err := files.ReadFile("releases.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := publish(data); err != nil {
		t.Fatal(err)
	}
	var key string
	if err := db.QueryRow("SELECT coalesce(r2_key,'') FROM release_assets WHERE id=$1", asset.ID).Scan(&key); err != nil || key != "releases/old/key" {
		t.Errorf("unchanged asset lost r2_key: key=%q err=%v", key, err)
	}
	var raw []map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	mutated := false
	for _, rel := range raw {
		if rel["tag_name"] != catalog.Load().Releases[0].Tag {
			continue
		}
		for _, item := range rel["assets"].([]any) {
			m := item.(map[string]any)
			if m["name"] == asset.Filename {
				m["size"] = asset.Size + 1
				mutated = true
			}
		}
	}
	if !mutated {
		t.Fatal("failed to locate test asset in releases.json")
	}
	mutatedData, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := publish(mutatedData); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("SELECT coalesce(r2_key,'') FROM release_assets WHERE id=$1", asset.ID).Scan(&key); err != nil || key != "" {
		t.Errorf("changed asset kept stale r2_key: key=%q err=%v", key, err)
	}

	// Verify withdrawn asset does not resurrect on restart while preserving download logs.
	withdrawn := catalog.Load().Releases[0].Assets[len(catalog.Load().Releases[0].Assets)-1]
	if _, err := db.Exec("INSERT INTO download_logs(id,asset_id) VALUES ($1,$2)", uuid.New(), withdrawn.ID); err != nil {
		t.Fatal(err)
	}
	var trimmed []map[string]any
	if err := json.Unmarshal(data, &trimmed); err != nil {
		t.Fatal(err)
	}
	for _, rel := range trimmed {
		if rel["tag_name"] != catalog.Load().Releases[0].Tag {
			continue
		}
		kept := []any{}
		for _, item := range rel["assets"].([]any) {
			if item.(map[string]any)["name"] != withdrawn.Filename {
				kept = append(kept, item)
			}
		}
		rel["assets"] = kept
	}
	trimmedData, err := json.Marshal(trimmed)
	if err != nil {
		t.Fatal(err)
	}
	if err := publish(trimmedData); err != nil {
		t.Fatal(err)
	}
	if err := bootstrapCatalog(); err != nil {
		t.Fatal(err)
	}
	for _, a := range catalog.Load().Releases[0].Assets {
		if a.ID == withdrawn.ID {
			t.Error("withdrawn asset resurrected after bootstrapCatalog")
		}
	}
	var logCount int
	if err := db.QueryRow("SELECT count(*) FROM download_logs WHERE asset_id=$1", withdrawn.ID).Scan(&logCount); err != nil || logCount == 0 {
		t.Errorf("withdrawn asset lost download logs: count=%d err=%v", logCount, err)
	}
	if _, err := db.Exec("UPDATE release_assets SET sync_status='removed'"); err != nil {
		t.Fatal(err)
	}
	if err := bootstrapCatalog(); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Load().Releases) != 0 {
		t.Error("all-removed database fell back to stale snapshot")
	}
	emptyDownload := get(h, "/download")
	if get(h, "/").Code != 200 || emptyDownload.Code != 200 || get(h, "/api/v1/update/latest").Code != 404 {
		t.Error("empty catalog handling failed")
	}
	emptyBody := emptyDownload.Body.String()
	if !strings.Contains(emptyBody, "OakVideoEditorCommunity/oak/releases") || !strings.Contains(emptyBody, "</html>") || strings.Contains(emptyBody, `class="package"`) {
		t.Error("empty download page did not render fallback state cleanly")
	}
	if err := publish(data); err != nil {
		t.Fatal(err)
	}

	nullID := uuid.NewString()
	if _, err := db.Exec(`INSERT INTO bug_reports(id,title,app_version,content,log_key,log_filename) VALUES ($1,'null filename','0.5.2','body','bug-reports/x/log',NULL)`, nullID); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", "/api/admin/bug-reports", nil)
	req.AddCookie(adminCookie(t, h))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "<nil>") || !strings.Contains(rec.Body.String(), `"log_filename":"log"`) {
		t.Errorf("null filename handling failed: %d %s", rec.Code, rec.Body.String())
	}
	checkReports(t, h)
	checkAccounts(t, h)
	checkAnnouncements(t, h)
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

func TestWebAdminLinks(t *testing.T) {
	h := site(t)
	for _, lang := range []string{"", "/en"} {
		home := get(h, lang+"/").Body.String()
		download := get(h, lang+"/download").Body.String()
		if !strings.Contains(home, `href="`+lang+`/download#webadmin"`) {
			t.Fatal("missing WebAdmin section link", lang)
		}
		for _, page := range []string{home, download} {
			if strings.Count(page, `id="webadmin"`) != 1 || !strings.Contains(page, "https://docs.oakvideoeditor.org"+lang+"/webadmin.html") {
				t.Fatal("missing localized WebAdmin guide", lang)
			}
		}
		for _, asset := range []string{"oak-webadmin-linux-amd64", "oak-webadmin-linux-arm64", "compose.yaml", "compose.tls.yaml", "SHA256SUMS"} {
			if !strings.Contains(download, "https://github.com/OakVideoEditorCommunity/oak-webadmin/releases/download/v0.1.1/"+asset+`"`) {
				t.Error("missing WebAdmin asset", asset)
			}
		}
	}
}

func TestAIEditingGuide(t *testing.T) {
	h := site(t)
	for _, lang := range []string{"", "/en"} {
		home := get(h, lang+"/").Body.String()
		if strings.Count(home, `id="ai"`) != 1 || !strings.Contains(home, `href="`+lang+`/#ai"`) {
			t.Errorf("missing AI section or navigation on %s/", lang)
		}
		for _, chapter := range []string{"assistant", "ai-edit", "ai-media"} {
			if !strings.Contains(home, "https://docs.oakvideoeditor.org"+lang+"/"+chapter+".html") {
				t.Errorf("missing %s link on %s/", chapter, lang)
			}
		}
	}
}

func TestHomeLayout(t *testing.T) {
	h := site(t)
	for _, path := range []string{"/", "/zh/", "/en/"} {
		home := get(h, path).Body.String()
		for _, fragment := range []string{`class="demo-disclosure"`, `id="editor"`, `href="/static/editor.png"`, `href="/static/webadmin-`} {
			if strings.Contains(home, fragment) {
				t.Errorf("%s contains unwanted %s", path, fragment)
			}
		}
		last := -1
		for _, id := range []string{"screenshot", "about", "features", "ai", "webadmin", "roadmap", "community"} {
			pos := strings.Index(home, `id="`+id+`"`)
			if pos <= last {
				t.Fatalf("%s missing or misplaced %s", path, id)
			}
			last = pos
		}
	}
}

func TestMacDownloads(t *testing.T) {
	h := site(t)
	for _, name := range []string{"Oak-macOS-Intel.dmg", "Oak-osx-x64.pkg", "Oak-macOS-amd64.dmg", "Oak-macOS-x86-64.dmg"} {
		if platform, arch := classify(name); platform != "macos" || arch != "x86_64" {
			t.Errorf("%s classified as %s/%s", name, platform, arch)
		}
	}
	const armOnly = `[{"tag_name":"v0.6.1","assets":[{"name":"Oak-macOS-arm64.dmg","browser_download_url":"https://github.com/example/repo/releases/download/v0.6.1/Oak-macOS-arm64.dmg"}]}]`
	if err := publish([]byte(armOnly)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get(h, "/download").Body.String(), "计划从 v0.6.2") || selectAsset(catalog.Load().Releases[0], url.Values{"platform": {"macos"}, "arch": {"intel"}}) != nil {
		t.Fatal("missing Intel notice or incorrect fallback to ARM")
	}
	const both = `[{"tag_name":"v0.6.2","assets":[
		{"name":"Oak-macOS-x86_64.dmg","browser_download_url":"https://github.com/example/repo/releases/download/v0.6.2/Oak-macOS-x86_64.dmg"},
		{"name":"Oak-macOS-arm64.dmg","browser_download_url":"https://github.com/example/repo/releases/download/v0.6.2/Oak-macOS-arm64.dmg"}
	]}]`
	if err := publish([]byte(both)); err != nil {
		t.Fatal(err)
	}
	rel := catalog.Load().Releases[0]
	for _, path := range []string{"/download", "/en/download", "/releases/v0.6.2"} {
		body := get(h, path).Body.String()
		if strings.Count(body, `data-platform="macos"`) != 2 || !strings.Contains(body, "macOS · Intel Mac") || !strings.Contains(body, "macOS · Apple") || strings.Contains(body, "计划从") {
			t.Errorf("invalid dual Mac listing at %s", path)
		}
		for _, asset := range rel.Assets {
			link := "/api/v1/releases/" + rel.ID + "/download?asset_id=" + asset.ID
			if !strings.Contains(body, link) || get(h, link).Header().Get("Location") != asset.URL {
				t.Errorf("wrong download for %s", asset.Filename)
			}
		}
	}
	for arch, want := range map[string]string{"": "arm64", "arm64": "arm64", "intel": "x86_64", "x64": "x86_64", "x86_64": "x86_64"} {
		got := get(h, "/api/v1/releases/latest/download?platform=macos&arch="+arch).Header().Get("Location")
		if !strings.HasSuffix(got, "-"+want+".dmg") {
			t.Errorf("arch %q redirected to %s", arch, got)
		}
	}
}

func TestReleaseTotals(t *testing.T) {
	h := site(t)
	data := []byte(`[{"tag_name":"v2","assets":[{"name":"a.exe","browser_download_url":"https://github.com/x/v2/a.exe","download_count":3},{"name":"b.dmg","browser_download_url":"https://github.com/x/v2/b.dmg","download_count":4}]},{"tag_name":"v1","assets":[{"name":"a.exe","browser_download_url":"https://github.com/x/v1/a.exe","download_count":5}]}]`)
	if err := publish(data); err != nil {
		t.Fatal(err)
	}
	rs := catalog.Load().Releases
	var stats struct {
		Total     int64
		ByRelease map[string]int64 `json:"per_release"`
	}
	if err := json.Unmarshal(get(h, "/api/v1/stats/downloads").Body.Bytes(), &stats); err != nil {
		t.Fatal(err)
	}
	if stats.Total != 12 || stats.ByRelease[rs[0].ID] != 7 || stats.ByRelease[rs[1].ID] != 5 {
		t.Fatalf("unexpected totals %+v", stats)
	}
	for _, r := range rs {
		page := get(h, "/en/releases/"+r.Tag).Body.String()
		if !strings.Contains(page, `data-release-id="`+r.ID+`" data-tag="`+r.Tag+`"`) {
			t.Fatal("wrong version counter")
		}
	}
}

func TestMirrorReplacement(t *testing.T) {
	a := Asset{Filename: "Oak.dmg", Digest: "sha256:" + strings.Repeat("a", 64), Updated: time.Now()}
	key := mirrorKey("v2", a)
	if staleMirror("v2", a, key, time.Time{}) || !staleMirror("v2", a, "releases/v2/Oak.dmg", a.Updated.Add(-time.Second)) {
		t.Fatal("incorrect digest or legacy timestamp comparison")
	}
	a.Digest = "sha256:" + strings.Repeat("b", 64)
	if !staleMirror("v2", a, key, time.Now()) || mirrorKey("v2", a) == key {
		t.Fatal("same-size replacement reused its previous mirror")
	}
}

func TestReportRequirements(t *testing.T) {
	h := site(t)
	for _, tc := range []struct{ field, value string }{
		{"email", " "}, {"email", "bad-address"}, {"email", "invalid@localhost"}, {"contact", "none"},
		{"version", "latest"}, {"version", "不知道"}, {"os", " "}, {"cpu", ""}, {"gpu", ""}, {"ram", "0"}, {"ram", "NaN"},
		{"steps", "卡"}, {"expected", " "}, {"content", "播放不正常"},
	} {
		t.Run(tc.field+"-"+tc.value, func(t *testing.T) {
			var body bytes.Buffer
			form := multipart.NewWriter(&body)
			fields := map[string]string{"title": "播放卡顿", "version": "v0.6.2", "os": "Fedora 43", "cpu": "Ryzen 5", "gpu": "RTX 4060", "ram": "16", "steps": "打开时间线并播放", "expected": "播放流畅", "content": "播放三秒后画面停止", "email": "user@example.com"}
			fields[tc.field] = tc.value
			for key, value := range fields {
				form.WriteField(key, value)
			}
			form.Close()
			req := httptest.NewRequest("POST", "/api/v1/bug-reports", &body)
			req.Header.Set("Content-Type", form.FormDataContentType())
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if w.Code != 400 {
				t.Fatalf("got %d %s", w.Code, w.Body)
			}
		})
	}
	for _, s := range []string{"微信：oak_test", "QQ: 12345678", "Telegram @oak_test"} {
		if !otherContact.MatchString(s) {
			t.Errorf("rejected contact %q", s)
		}
	}
}

func TestReportNavigation(t *testing.T) {
	h := site(t)
	for _, base := range []string{"", "/zh", "/en"} {
		for _, path := range []string{"/", "/download", "/announcements", "/bug-report", "/admin"} {
			body := get(h, base+path).Body.String()
			nav, _, _ := strings.Cut(body, "</nav>")
			if !strings.Contains(nav, `href="`+base+`/bug-report"`) {
				t.Errorf("missing feedback navigation on %s", base+path)
			}
		}
	}
}

func TestFlatpakDownload(t *testing.T) {
	h := site(t)
	const commands = `flatpak remote-add --user --if-not-exists oak https://flatpak.oakvideoeditor.org/oak.flatpakrepo
flatpak install --user oak io.github.OakVideoEditorCommunity.Oak`
	for _, base := range []string{"", "/zh", "/en"} {
		page := get(h, base+"/download").Body.String()
		if !strings.Contains(page, `id="flatpak-commands">`+commands+`</code>`) || !strings.Contains(page, "flatpak override --user --filesystem=host io.github.OakVideoEditorCommunity.Oak") || !strings.Contains(page, `href="#flatpak"`) || !strings.Contains(page, `id="flatpak"`) {
			t.Errorf("missing Flatpak instructions on %s/download", base)
		}
	}
}

func TestRoadmap(t *testing.T) {
	h := site(t)
	for _, base := range []string{"", "/en"} {
		_, body, _ := strings.Cut(get(h, base+"/").Body.String(), `id="roadmap"`)
		roadmap, _, _ := strings.Cut(body, "</section>")
		for _, term := range []string{"Oak Effects", "JavaScript", "wiggle(5, 10)", `loopOut("pingpong")`, "DiT"} {
			if !strings.Contains(roadmap, term) {
				t.Errorf("%s roadmap missing %s", base, term)
			}
		}
	}
}
