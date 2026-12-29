package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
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
	ID       string    `json:"id"`
	Platform string    `json:"platform"`
	Arch     string    `json:"arch"`
	Filename string    `json:"filename"`
	Size     int64     `json:"size_bytes"`
	Status   string    `json:"sync_status"`
	Digest   string    `json:"-"`
	Updated  time.Time `json:"-"`
	URL, Key string    `json:"-"`
	Count    int64     `json:"-"`
}

func (a Asset) Label() string {
	return map[string]string{
		"windows": "Windows", "macos": "macOS", "appimage": "Linux AppImage",
		"arch": "Arch Linux", "fedora": "Fedora", "debian": "Debian",
		"openkylin-arm": "openKylin ARM", "openkylin-x86": "openKylin x86",
	}[a.Platform]
}

func (r Release) HasMac(arch string) bool {
	for _, a := range r.Assets {
		if a.Platform == "macos" && a.Arch == arch {
			return true
		}
	}
	return false
}

func (a Asset) ArchLabel() string {
	switch strings.ToLower(a.Arch) {
	case "arm64", "aarch64":
		return "ARM64"
	case "x86_64", "amd64", "x64":
		return "x86_64"
	default:
		return a.Arch
	}
}

func (a Asset) Ext() string {
	for _, f := range formats {
		if len(a.Filename) >= len(f.ext) && strings.EqualFold(a.Filename[len(a.Filename)-len(f.ext):], f.ext) {
			return a.Filename[len(a.Filename)-len(f.ext):]
		}
	}
	return ""
}

func (a Asset) MB() string               { return fmt.Sprintf("%.1f MB", float64(a.Size)/1e6) }
func (r Release) matches(id string) bool { return id == r.ID || id == r.Tag || id == r.Version }

type Catalog struct {
	Releases []Release `json:"releases"`
}

var catalog atomic.Pointer[Catalog]
var githubAPIBase = "https://api.github.com"
var formats = []struct{ ext, name string }{{".exe", "windows"}, {".msi", "windows"}, {".dmg", "macos"}, {".pkg", "macos"}, {".appimage", "appimage"}, {".deb", "debian"}, {".rpm", "fedora"}, {".pkg.tar.zst", "arch"}}

func sortAssets(assets []Asset) {
	sort.SliceStable(assets, func(i, j int) bool {
		rank := func(s string) int {
			for k, f := range formats {
				if s == f.name {
					return k
				}
			}
			return len(formats)
		}
		// Preserve Apple silicon as the default for older macOS clients without an arch.
		if assets[i].Platform == "macos" && assets[j].Platform == "macos" {
			return assets[i].Arch == "arm64" && assets[j].Arch != "arm64"
		}
		return rank(assets[i].Platform) < rank(assets[j].Platform)
	})
}

func bootstrapCatalog() error {
	if db == nil {
		if data, err := os.ReadFile(filepath.Join(directory(), "catalog.json")); err == nil {
			if err = publish(data); err == nil {
				return nil
			}
			log.Print("invalid cached catalog: ", err)
		}
	}
	if db != nil {
		c, hasRows, err := loadCatalogFromDB()
		if err == nil && hasRows {
			catalog.Store(c)
			return nil
		}
		if err != nil {
			log.Print("load releases from db: ", err)
			data, readErr := files.ReadFile("releases.json")
			if readErr != nil {
				return readErr
			}
			c, parseErr := parseCatalog(data)
			if parseErr != nil {
				return parseErr
			}
			catalog.Store(c)
			return nil
		}
	}
	data, err := files.ReadFile("releases.json")
	if err != nil {
		return err
	}
	return publish(data)
}

func classify(name string) (string, string) {
	n := strings.ToLower(name)
	if strings.Contains(n, "debug") || strings.Contains(n, "symbols") {
		return "", ""
	}
	arch := ""
	if strings.Contains(n, "arm64") || strings.Contains(n, "aarch64") {
		arch = "arm64"
	} else if strings.Contains(n, "x64") || strings.Contains(n, "amd64") || strings.Contains(n, "x86_64") || strings.Contains(n, "x86-64") {
		arch = "x86_64"
	}
	for _, f := range formats {
		if strings.HasSuffix(n, f.ext) {
			if f.name == "macos" && arch == "" {
				for _, part := range strings.FieldsFunc(n, func(r rune) bool { return strings.ContainsRune("-_. ", r) }) {
					if part == "intel" || part == "intel64" {
						arch = "x86_64"
					}
				}
			}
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

// Keep only the public fields needed by the download catalog and local cache.
type githubRelease struct {
	Tag        string    `json:"tag_name"`
	Body       string    `json:"body"`
	Draft      bool      `json:"draft,omitempty"`
	Prerelease bool      `json:"prerelease"`
	Published  time.Time `json:"published_at"`
	Assets     []struct {
		Name    string    `json:"name"`
		Size    int64     `json:"size"`
		URL     string    `json:"browser_download_url"`
		Count   int64     `json:"download_count"`
		Digest  string    `json:"digest,omitempty"`
		Updated time.Time `json:"updated_at"`
	} `json:"assets"`
}

// Asset URLs survive database reloads, including when downloads use an R2 mirror.
func (r Release) Repository() string {
	editor := editorRepoURL()
	for _, a := range r.Assets {
		if strings.HasPrefix(a.URL, editor+"/releases/download/") {
			return editor
		}
	}
	return releaseRepoURL()
}

func parseCatalog(data []byte) (*Catalog, error) {
	var raw []githubRelease
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	c := new(Catalog)
	seen := make(map[string]bool)
	for _, src := range raw {
		if src.Draft || src.Tag == "" || seen[src.Tag] {
			continue
		}
		rel := Release{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte(src.Tag)).String(), Version: strings.TrimPrefix(src.Tag, "v"), Tag: src.Tag, Date: src.Published, Notes: src.Body, Pre: src.Prerelease || strings.Contains(src.Tag, "-")}
		for _, file := range src.Assets {
			p, a := classify(file.Name)
			if p == "" || !strings.HasPrefix(file.URL, "https://github.com/") {
				continue
			}
			rel.Assets = append(rel.Assets, Asset{ID: uuid.NewSHA1(uuid.NameSpaceURL, []byte(file.URL)).String(), Filename: file.Name, Platform: p, Arch: a, URL: file.URL, Size: file.Size, Status: "ready", Count: file.Count, Digest: file.Digest, Updated: file.Updated})
		}
		if len(rel.Assets) == 0 {
			continue
		}
		// oak-editor is fetched first in priority order, regardless of response timing.
		seen[src.Tag] = true
		sortAssets(rel.Assets)
		c.Releases = append(c.Releases, rel)
	}
	if len(c.Releases) == 0 {
		return nil, fmt.Errorf("no published packages")
	}
	sort.SliceStable(c.Releases, func(i, j int) bool { return c.Releases[i].Date.After(c.Releases[j].Date) })
	return c, nil
}

func storeCatalog(c *Catalog) error {
	if db != nil {
		if err := persist(c); err != nil {
			return err
		}
	}
	catalog.Store(c)
	return nil
}

func publish(data []byte) error {
	c, err := parseCatalog(data)
	if err != nil {
		return err
	}
	return storeCatalog(c)
}

func selectAsset(rel Release, q url.Values) *Asset {
	p, id, arch := strings.ToLower(q.Get("platform")), q.Get("asset_id"), q.Get("arch")
	if p == "macos" {
		switch strings.ToLower(arch) {
		case "intel", "intel64", "x64", "amd64", "x86-64", "x86_64":
			arch = "x86_64"
		case "aarch64", "arm64":
			arch = "arm64"
		}
	}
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
		if len(list) == 0 {
			http.NotFound(w, r)
			return
		}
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
		w.Header().Set("Cache-Control", "no-store")
		http.Redirect(w, r, target, 302)
		return
	}
	http.NotFound(w, r)
}

type syncProgress struct {
	Running   bool       `json:"running"`
	Stage     string     `json:"stage"`
	Actor     string     `json:"actor"`
	Tag       string     `json:"tag"`
	Finished  *time.Time `json:"last_finished_at"`
	Result    string     `json:"last_result"`
	Releases  int        `json:"releases"`
	Total     int        `json:"total"`
	Completed int        `json:"completed"`
	Skipped   int        `json:"skipped"`
	File      string     `json:"file"`
	Attempt   int        `json:"attempt"`
	Bytes     int64      `json:"bytes"`
	Size      int64      `json:"size"`
	Failed    []string   `json:"failed"`
}

var syncState struct {
	sync.Mutex
	progress syncProgress
}

func progress(change func(*syncProgress)) {
	syncState.Lock()
	defer syncState.Unlock()
	if syncState.progress.Running {
		change(&syncState.progress)
	}
}

func syncStatus(w http.ResponseWriter, r *http.Request) {
	syncState.Lock()
	state := syncState.progress
	syncState.Unlock()
	respond(w, state)
}

func syncNow(w http.ResponseWriter, r *http.Request) {
	var body struct{ Tag string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err != io.EOF {
		http.Error(w, "invalid JSON", 400)
		return
	}
	if !startSync(strings.TrimSpace(body.Tag), r.PathValue("actor")) {
		http.Error(w, "sync running", 409)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(202)
	respond(w, object{"message": "sync started"})
}

func startSync(tag, actor string) bool {
	syncState.Lock()
	defer syncState.Unlock()
	if syncState.progress.Running {
		return false
	}
	syncState.progress = syncProgress{Running: true, Stage: "github", Actor: actor, Tag: tag}
	go func() {
		result, err := refresh(tag, true)
		progress(func(p *syncProgress) {
			now := time.Now()
			p.Finished = &now
			p.Running = false
			p.Stage = "done"
			p.Result = result
			if err != nil {
				p.Stage = "error"
				p.Result = err.Error()
			}
		})
	}()
	return true
}

func hasReleaseTag(rels []Release, tag string) bool {
	for _, r := range rels {
		if r.Tag == tag {
			return true
		}
	}
	return false
}

func fetchReleases(repo string) ([]githubRelease, error) {
	endpoint := githubAPIBase + "/repos/" + url.PathEscape(env("GITHUB__OWNER", "OakVideoEditorCommunity")) + "/" + url.PathEscape(repo) + "/releases?per_page=100"
	client := http.Client{Timeout: 20 * time.Second}
	var all []githubRelease
	for page := 1; ; page++ {
		req, err := http.NewRequest("GET", fmt.Sprintf("%s&page=%d", endpoint, page), nil)
		if err != nil {
			return nil, err
		}
		if tok := env("GITHUB__TOKEN", ""); tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
		res, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			return nil, fmt.Errorf("GitHub: %s", res.Status)
		}
		data, err := io.ReadAll(io.LimitReader(io.TeeReader(res.Body, progressWriter{}), (16<<20)+1))
		res.Body.Close()
		if err != nil {
			return nil, err
		}
		if len(data) > 16<<20 {
			return nil, fmt.Errorf("release response exceeds 16 MiB")
		}
		var batch []githubRelease
		if err = json.Unmarshal(data, &batch); err != nil {
			return nil, err
		}
		if batch == nil {
			return nil, fmt.Errorf("invalid release list")
		}
		for _, r := range batch {
			if !r.Draft {
				all = append(all, r)
			}
		}
		if !strings.Contains(res.Header.Get("Link"), `rel="next"`) {
			return all, nil
		}
	}
}

func refresh(tag string, mirror bool) (string, error) {
	tag = strings.TrimSpace(tag)
	repos := []string{"oak-editor"}
	if legacy := env("GITHUB__REPO", "oak"); legacy != "oak-editor" {
		repos = append(repos, legacy)
	}
	results := make([][]githubRelease, len(repos))
	errs := make([]error, len(repos))
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Go(func() { results[i], errs[i] = fetchReleases(repo) })
	}
	wg.Wait()
	// Never mark packages as withdrawn because one source was unavailable.
	progress(func(p *syncProgress) { p.Stage = "validate"; p.Bytes = 0 })
	var combined []githubRelease
	for i, err := range errs {
		if err != nil {
			return "", fmt.Errorf("%s: %w", repos[i], err)
		}
		combined = append(combined, results[i]...)
	}
	data, err := json.Marshal(combined)
	if err != nil {
		return "", err
	}
	c, err := parseCatalog(data)
	if err != nil {
		return "", err
	}
	if tag != "" && !hasReleaseTag(c.Releases, tag) {
		return "", fmt.Errorf("release tag %q not found", tag)
	}
	progress(func(p *syncProgress) { p.Stage = "save"; p.Releases = len(c.Releases) })
	if db == nil {
		if err = privateWrite("catalog.json", data); err != nil {
			return "", err
		}
	}
	if err = storeCatalog(c); err != nil {
		return "", err
	}
	rels := catalog.Load().Releases
	if mirror {
		if store == nil {
			if tag != "" {
				return fmt.Sprintf("metadata refreshed for %s (R2 mirror disabled)", tag), nil
			}
			return fmt.Sprintf("metadata refreshed (%d releases; R2 mirror disabled)", len(rels)), nil
		}
		return mirrorAssets(tag, data, mirrorOne)
	}
	return fmt.Sprintf("metadata refreshed (%d releases)", len(rels)), nil
}

// Count bytes read from the current response. A file only counts as complete
// after object storage and the database both acknowledge it.
type progressWriter struct{}

func (progressWriter) Write(data []byte) (int, error) {
	progress(func(p *syncProgress) { p.Bytes += int64(len(data)) })
	return len(data), nil
}
