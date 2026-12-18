package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

type Release struct {
	ID      string    `json:"id"`
	Version string    `json:"version"`
	Tag     string    `json:"tag_name"`
	Notes   string    `json:"release_notes"`
	Date    time.Time `json:"published_at"`
	Pre     bool      `json:"is_prerelease"`
	Assets  []Asset   `json:"assets"`
}

type Asset struct {
	ID       string `json:"id"`
	Platform string `json:"platform"`
	Arch     string `json:"arch"`
	Filename string `json:"filename"`
	Size     int64  `json:"size_bytes"`
	Status   string `json:"sync_status"`
	URL, Key string `json:"-"`
	Count    int64  `json:"-"`
}

func (a Asset) Label() string {
	return map[string]string{
		"windows": "Windows", "macos": "macOS", "appimage": "Linux AppImage",
		"arch": "Arch Linux", "fedora": "Fedora", "debian": "Debian",
		"openkylin-arm": "openKylin ARM", "openkylin-x86": "openKylin x86",
	}[a.Platform]
}

func (a Asset) MB() string               { return fmt.Sprintf("%.1f MB", float64(a.Size)/1e6) }
func (r Release) matches(id string) bool { return id == r.ID || id == r.Tag || id == r.Version }

type Catalog struct {
	Releases []Release `json:"releases"`
}

var catalog atomic.Pointer[Catalog]
var formats = []struct{ ext, name string }{{".exe", "windows"}, {".msi", "windows"}, {".dmg", "macos"}, {".pkg", "macos"}, {".appimage", "appimage"}, {".deb", "debian"}, {".rpm", "fedora"}, {".pkg.tar.zst", "arch"}}

func classify(name string) (string, string) {
	n := strings.ToLower(name)
	if strings.Contains(n, "debug") || strings.Contains(n, "symbols") {
		return "", ""
	}
	arch := ""
	if strings.Contains(n, "arm64") || strings.Contains(n, "aarch64") {
		arch = "arm64"
	} else if strings.Contains(n, "x64") || strings.Contains(n, "amd64") || strings.Contains(n, "x86_64") {
		arch = "x86_64"
	}
	for _, f := range formats {
		if strings.HasSuffix(n, f.ext) {
			if f.ext == ".deb" && strings.Contains(n, "openkylin") {
				if arch == "arm64" {
					return "openkylin-arm", arch
				}
				return "openkylin-x86", arch
			}
			return f.name, arch
		}
	}
	return "", ""
}

func publish(data []byte) error {
	var raw []struct {
		Tag               string `json:"tag_name"`
		Body              string
		Draft, Prerelease bool
		Published         time.Time `json:"published_at"`
		Assets            []struct {
			Name  string
			Size  int64
			URL   string `json:"browser_download_url"`
			Count int64  `json:"download_count"`
		}
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	c := new(Catalog)
	for _, src := range raw {
		if src.Draft || src.Tag == "" {
			continue
		}
		rel := Release{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte(src.Tag)).String(), Version: strings.TrimPrefix(src.Tag, "v"), Tag: src.Tag, Date: src.Published, Notes: src.Body, Pre: src.Prerelease || strings.Contains(src.Tag, "-")}
		for _, file := range src.Assets {
			p, a := classify(file.Name)
			if p == "" || !strings.HasPrefix(file.URL, "https://github.com/") {
				continue
			}
			rel.Assets = append(rel.Assets, Asset{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte(file.URL)).String(), Filename: file.Name, Platform: p, Arch: a, URL: file.URL, Size: file.Size, Status: "ready", Count: file.Count})
		}
		if len(rel.Assets) == 0 {
			continue
		}
		sort.SliceStable(rel.Assets, func(i, j int) bool {
			rank := func(s string) int {
				for k, f := range formats {
					if s == f.name {
						return k
					}
				}
				return len(formats)
			}
			return rank(rel.Assets[i].Platform) < rank(rel.Assets[j].Platform)
		})
		c.Releases = append(c.Releases, rel)
	}
	if len(c.Releases) == 0 {
		return fmt.Errorf("no published packages")
	}
	sort.SliceStable(c.Releases, func(i, j int) bool { return c.Releases[i].Date.After(c.Releases[j].Date) })
	if db != nil {
		if err := persist(c); err != nil {
			return err
		}
	}
	catalog.Store(c)
	return nil
}

func selectAsset(rel Release, q url.Values) *Asset {
	p, id, arch := strings.ToLower(q.Get("platform")), q.Get("asset_id"), q.Get("arch")
	for _, a := range rel.Assets {
		if id != "" {
			if a.ID == id {
				return &a
			}
			continue
		}
		if (a.Platform == p || p == "linux" && a.Platform != "windows" && a.Platform != "macos") && (arch == "" || a.Arch == arch) {
			return &a
		}
	}
	return nil
}

func releaseAPI(w http.ResponseWriter, r *http.Request) {
	c := catalog.Load()
	list := c.Releases
	switch r.URL.Path {
	case "/api/v1/releases":
		respond(w, c)
		return
	case "/api/v1/stats/downloads":
		stats(w, c)
		return
	case "/api/v1/update/latest":
		rel := list[0]
		for _, v := range list {
			if !v.Pre {
				rel = v
				break
			}
		}
		var link string
		if a := selectAsset(rel, r.URL.Query()); a != nil {
			path := "/api/v1/releases/" + rel.ID + "/download?asset_id=" + a.ID
			link = path
		}
		respond(w, object{"version": rel.Version, "tag_name": rel.Tag, "notes": rel.Notes, "published_at": rel.Date, "is_prerelease": rel.Pre, "download_url": link})
		return
	}
	id := r.PathValue("id")
	for _, rel := range list {
		if id != "latest" && !rel.matches(id) {
			continue
		}
		if !strings.HasSuffix(r.URL.Path, "/download") {
			respond(w, rel)
			return
		}
		a := selectAsset(rel, r.URL.Query())
		if a == nil {
			break
		}
		target := a.URL
		if store != nil && a.Key != "" {
			if u, e := signed(a.Key, a.Filename); e == nil {
				target = u
			}
		}
		if db != nil && r.Method == "GET" {
			db.ExecContext(r.Context(), "INSERT INTO download_logs(id,asset_id) VALUES ($1,$2)", uuid.New(), a.ID)
		}
		http.Redirect(w, r, target, 302)
		return
	}
	http.NotFound(w, r)
}

var syncState struct {
	sync.Mutex
	running  bool
	finished *time.Time
	result   string
}

func syncStatus(w http.ResponseWriter, r *http.Request) {
	syncState.Lock()
	defer syncState.Unlock()
	respond(w, object{"running": syncState.running, "last_finished_at": syncState.finished, "last_result": syncState.result})
}

func syncNow(w http.ResponseWriter, r *http.Request) {
	var body struct{ Tag string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err != io.EOF {
		http.Error(w, "invalid JSON", 400)
		return
	}
	if !startSync(body.Tag, true) {
		http.Error(w, "sync running", 400)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(202)
	respond(w, object{"message": "sync started"})
}

func startSync(tag string, mirror bool) bool {
	syncState.Lock()
	defer syncState.Unlock()
	if syncState.running {
		return false
	}
	syncState.running = true
	go func() {
		result := "ok"
		if err := refresh(tag, mirror); err != nil {
			result = err.Error()
		}
		syncState.Lock()
		defer syncState.Unlock()
		now := time.Now()
		syncState.finished = &now
		syncState.running = false
		syncState.result = result
	}()
	return true
}

func refresh(tag string, mirror bool) error {
	endpoint := "https://api.github.com/repos/" + url.PathEscape(env("GITHUB__OWNER", "OakVideoEditorCommunity")) + "/" + url.PathEscape(env("GITHUB__REPO", "oak")) + "/releases?per_page=100"
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return err
	}
	if tok := env("GITHUB__TOKEN", ""); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	client := http.Client{Timeout: 20 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("GitHub: %s", res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return err
	}
	if err = publish(data); err != nil {
		return err
	}
	if mirror && store != nil {
		return mirrorAssets(tag, data)
	}
	return nil
}
