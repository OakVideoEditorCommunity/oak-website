package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func adminRequestTest(h http.Handler, c *http.Cookie, path, body string) *httptest.ResponseRecorder {
	method := "GET"
	if body != "" {
		method = "POST"
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("X-Oak-Request", "admin")
	if c != nil {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}
func adminCookie(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	list, err := readAccounts()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) == 0 {
		if err := initAdmin("alice", strings.NewReader("test-password-01")); err != nil {
			t.Fatal(err)
		}
	}
	return signIn(t, h, `{"username":"alice","password":"test-password-01"}`)
}
func signIn(t *testing.T, h http.Handler, body string) *http.Cookie {
	t.Helper()
	w := adminRequestTest(h, nil, "/api/admin/login", body)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body)
	}
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/api/" {
		t.Fatal("cookie flags")
	}
	return c
}
func TestAdminAccounts(t *testing.T) { checkAccounts(t, site(t)) }
func checkAccounts(t *testing.T, h http.Handler) {
	t.Helper()
	alice := adminCookie(t, h)
	if initAdmin("intruder", strings.NewReader("test-password-03")) == nil {
		t.Fatal("bootstrap remained open")
	}
	const accounts = "/api/admin/accounts"
	const bobJSON = `{"action":"create","username":"bob","password":"test-password-02"}`
	check := func(c *http.Cookie, path, body string, status int) {
		t.Helper()
		w := adminRequestTest(h, c, path, body)
		if w.Code != status || strings.Contains(w.Body.String(), "password_hash") {
			t.Fatalf("%s got %d %s", path, w.Code, w.Body)
		}
	}
	for _, path := range []string{accounts, "/api/admin/releases/sync/status", "/api/admin/bug-reports"} {
		check(nil, path, "", 401)
	}
	check(nil, accounts, bobJSON, 401)
	check(nil, "/api/admin/releases/sync", "{}", 401)
	req := httptest.NewRequest("GET", "/api/admin/bug-reports", nil)
	t.Setenv("APP__ADMIN__TOKEN", "retired")
	req.Header.Set("Authorization", "Bearer retired")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal("legacy key accepted")
	}
	req = httptest.NewRequest("POST", accounts, strings.NewReader(bobJSON))
	req.AddCookie(alice)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal("missing CSRF check")
	}
	req.Header.Set("X-Oak-Request", "admin")
	req.Header.Set("Origin", "https://other.example")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatal("cross origin")
	}
	check(alice, accounts, `{"action":"disable","username":"alice"}`, 409)
	check(alice, accounts, bobJSON, 200)
	check(alice, accounts, bobJSON, 409)
	bob := signIn(t, h, bobJSON)
	check(bob, accounts, "", 200)
	check(bob, "/api/admin/bug-reports", "", 200)
	check(alice, accounts, `{"action":"disable","username":"bob"}`, 200)
	check(bob, accounts, "", 401)
	check(nil, "/api/admin/login", bobJSON, 401)
	check(alice, accounts, `{"action":"enable","username":"bob"}`, 200)
	check(bob, accounts, "", 401)
	bob = signIn(t, h, bobJSON)
	check(bob, accounts, `{"action":"password","username":"bob","password":"test-password-03"}`, 403)
	check(bob, accounts, `{"action":"password","username":"bob","currentPassword":"test-password-02","password":"test-password-03"}`, 200)
	check(bob, accounts, "", 401)
	check(nil, "/api/admin/login", bobJSON, 401)
	check(alice, "/api/admin/logout", "{}", 200)
	check(alice, accounts, "", 401)
}
func TestAdminSync(t *testing.T) {
	h := site(t)
	cookie := adminCookie(t, h)
	release := make(chan struct{})
	data, _ := files.ReadFile("releases.json")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-release; w.Write(data) }))
	defer srv.Close()
	prev := githubAPIBase
	githubAPIBase = srv.URL
	defer func() { githubAPIBase = prev }()
	const path = "/api/admin/releases/sync"
	status := func() syncProgress {
		var state syncProgress
		w := adminRequestTest(h, cookie, path+"/status", "")
		if json.Unmarshal(w.Body.Bytes(), &state) != nil {
			t.Fatal(w.Body)
		}
		return state
	}
	first := adminRequestTest(h, cookie, path, "{}")
	during := status()
	again := adminRequestTest(h, cookie, path, "{}")
	close(release)
	if first.Code != 202 || again.Code != 409 || !during.Running || during.Stage != "github" || during.Actor != "alice" {
		t.Error("concurrent sync")
	}
	deadline := time.Now().Add(3 * time.Second)
	for status().Running && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond * 5)
	}
	if end := status(); end.Stage != "done" || end.Releases == 0 || end.Finished == nil {
		t.Fatal(end)
	}
}

func TestMirrorProgress(t *testing.T) {
	site(t)
	data, err := files.ReadFile("releases.json")
	if err != nil {
		t.Fatal(err)
	}
	sample := catalog.Load().Releases[0]
	sample.Assets = append([]Asset(nil), sample.Assets[:3]...)
	sample.Assets[0].Key = "already-mirrored"
	catalog.Store(&Catalog{Releases: []Release{sample}})
	syncState.Lock()
	syncState.progress = syncProgress{Running: true}
	syncState.Unlock()
	defer func() { syncState.Lock(); syncState.progress = syncProgress{}; syncState.Unlock() }()
	calls := 0
	upload := func(id string, file Asset) error {
		calls++
		(progressWriter{}).Write([]byte("chunk"))
		syncState.Lock()
		p := syncState.progress
		syncState.Unlock()
		if p.Total != 3 || p.Bytes != 5 || p.File != file.Filename || p.Skipped != 1 || p.Size != file.Size || p.Attempt < 1 {
			t.Errorf("incorrect transfer state: %+v", p)
		}
		if file.ID == sample.Assets[1].ID {
			return io.ErrUnexpectedEOF
		}
		return nil
	}
	if _, err := mirrorAssets("", data, upload); err == nil {
		t.Fatal("expected partial failure")
	}
	syncState.Lock()
	p := syncState.progress
	syncState.Unlock()
	if calls != 4 || len(p.Failed) != 1 || p.Completed != 3 || p.File != "" {
		t.Fatalf("incorrect final state: %+v", p)
	}
}
