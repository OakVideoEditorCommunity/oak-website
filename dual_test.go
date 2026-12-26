package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDualSourceRefresh(t *testing.T) {
	h := site(t)
	t.Setenv("APP__GITHUB__OWNER", "OakVideoEditorCommunity")
	t.Setenv("APP__GITHUB__REPO", "oak")
	previous := githubAPIBase
	defer func() { githubAPIBase = previous }()
	old := get(h, "/releases/v0.5.2-alpha").Body.String()
	if !strings.Contains(old, "/oak/releases/tag/v0.5.2-alpha") || !strings.Contains(old, `<span class="tag ext">.AppImage</span>`) {
		t.Fatal("legacy release link or AppImage missing")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const base = "/repos/OakVideoEditorCommunity/"
		switch r.URL.Path {
		case base + "oak-editor/releases":
			fmt.Fprint(w, `[{"tag_name":"v2","published_at":"2026-12-20T00:00:00Z","body":"editor","assets":[{"name":"setup.exe","browser_download_url":"https://github.com/OakVideoEditorCommunity/oak-editor/releases/download/v2/setup.exe"}]}]`)
		case base + "oak/releases":
			if r.URL.Query().Get("page") == "1" {
				w.Header().Set("Link", `<https://api.github.com/repos/OakVideoEditorCommunity/oak/releases?page=2>; rel="next"`)
				fmt.Fprint(w, `[{"tag_name":"v2","published_at":"2026-12-21T00:00:00Z","body":"old","assets":[{"name":"other.deb","browser_download_url":"https://github.com/OakVideoEditorCommunity/oak/releases/download/v2/other.deb"}]}]`)
			} else {
				fmt.Fprint(w, `[{"tag_name":"v1","assets":[{"name":"old.exe","browser_download_url":"https://github.com/OakVideoEditorCommunity/oak/releases/download/v1/old.exe"}]}]`)
			}
		default:
			http.Error(w, "offline", 503)
		}
	}))
	defer srv.Close()
	githubAPIBase = srv.URL
	if _, err := refresh("v1", false); err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		list := catalog.Load().Releases
		if len(list) != 2 || list[0].Tag != "v2" || list[0].Notes != "editor" || len(list[0].Assets) != 1 || list[0].Repository() != editorRepoURL() || list[1].Tag != "v1" || list[1].Repository() != releaseRepoURL() {
			t.Fatalf("unexpected catalog: %+v", list)
		}
	}
	check()
	if err := bootstrapCatalog(); err != nil {
		t.Fatal(err)
	}
	check()
	before := catalog.Load()
	path := filepath.Join(directory(), "catalog.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP__GITHUB__REPO", "offline")
	if _, err := refresh("", false); err == nil || !strings.Contains(err.Error(), "offline") {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil || catalog.Load() != before || string(data) != string(after) {
		t.Fatal("partial response replaced catalog")
	}
}
