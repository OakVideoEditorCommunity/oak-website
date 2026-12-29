package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var db *sql.DB
var store *minio.Client
var bucket = env("R2__BUCKET_NAME", "oak-releases")

func setupStorage() {
	dsn := env("DATABASE__URL", "")
	if dsn == "" {
		return
	}
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(12)
	schema, _ := files.ReadFile("schema.sql")
	if _, err = db.Exec(string(schema)); err != nil {
		log.Fatal(err)
	}
	if endpoint := env("R2__ENDPOINT_URL", ""); endpoint != "" {
		u, e := url.Parse(endpoint)
		if e != nil || u.Scheme != "https" {
			log.Fatal("invalid R2 endpoint")
		}
		store, err = minio.New(u.Host, &minio.Options{Secure: true, Region: env("R2__REGION", "auto"), Creds: credentials.NewStaticV4(env("R2__ACCESS_KEY_ID", ""), env("R2__SECRET_ACCESS_KEY", ""), "")})
		if err != nil {
			log.Fatal(err)
		}
	}
}

func signed(key, name string) (string, error) {
	q := url.Values{"response-content-disposition": {mime.FormatMediaType("attachment", map[string]string{"filename": name})}}
	u, err := store.PresignedGetObject(context.Background(), bucket, key, time.Hour, q)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// Preserve UUIDs and mirrored object keys from the original SeaORM tables.
func loadCatalogFromDB() (*Catalog, bool, error) {
	rows, err := db.Query("SELECT id,version,tag_name,coalesce(release_notes,''),is_prerelease,published_at FROM releases ORDER BY published_at DESC NULLS LAST")
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var rels []Release
	index := map[string]int{}
	for rows.Next() {
		var r Release
		var published sql.NullTime
		if err := rows.Scan(&r.ID, &r.Version, &r.Tag, &r.Notes, &r.Pre, &published); err != nil {
			return nil, false, err
		}
		r.Version = strings.TrimPrefix(r.Tag, "v")
		r.Pre = r.Pre || strings.Contains(r.Tag, "-")
		if published.Valid {
			r.Date = published.Time
		}
		index[r.ID] = len(rels)
		rels = append(rels, r)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(rels) == 0 {
		return nil, false, nil
	}
	assetRows, err := db.Query("SELECT id,release_id,platform,coalesce(arch,''),filename,github_url,coalesce(r2_key,''),coalesce(size_bytes,0),sync_status FROM release_assets WHERE sync_status<>'removed'")
	if err != nil {
		return nil, true, err
	}
	defer assetRows.Close()
	for assetRows.Next() {
		var a Asset
		var relID string
		if err := assetRows.Scan(&a.ID, &relID, &a.Platform, &a.Arch, &a.Filename, &a.URL, &a.Key, &a.Size, &a.Status); err != nil {
			return nil, true, err
		}
		if idx, ok := index[relID]; ok {
			rels[idx].Assets = append(rels[idx].Assets, a)
		}
	}
	if err := assetRows.Err(); err != nil {
		return nil, true, err
	}
	c := &Catalog{Releases: []Release{}}
	for _, r := range rels {
		if len(r.Assets) == 0 {
			continue
		}
		sortAssets(r.Assets)
		c.Releases = append(c.Releases, r)
	}
	sort.SliceStable(c.Releases, func(i, j int) bool { return c.Releases[i].Date.After(c.Releases[j].Date) })
	return c, true, nil
}

func persist(c *Catalog) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	activeIDs := []string{}
	for i := range c.Releases {
		r := &c.Releases[i]
		err = tx.QueryRow("SELECT id FROM releases WHERE tag_name=$1 LIMIT 1", r.Tag).Scan(&r.ID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		err = tx.QueryRow(`INSERT INTO releases(id,version,tag_name,release_notes,is_prerelease,published_at)
 VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT(id) DO UPDATE SET release_notes=$4,is_prerelease=$5,published_at=$6,updated_at=now() RETURNING id`, r.ID, r.Version, r.Tag, r.Notes, r.Pre, r.Date).Scan(&r.ID)
		if err != nil {
			return err
		}
		for j := range r.Assets {
			a := &r.Assets[j]
			var key string
			var synced sql.NullTime
			err = tx.QueryRow("SELECT id,coalesce(r2_key,''),synced_at FROM release_assets WHERE release_id=$1 AND filename=$2 LIMIT 1", r.ID, a.Filename).Scan(&a.ID, &key, &synced)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			stale := staleMirror(r.ID, *a, key, synced.Time)
			err = tx.QueryRow(`INSERT INTO release_assets(id,release_id,platform,arch,filename,github_url,size_bytes,sync_status)
 VALUES ($1,$2,$3,$4,$5,$6,$7,'ready') ON CONFLICT(id) DO UPDATE SET
 platform=$3,arch=$4,sync_status='ready',
 r2_key=CASE WHEN $8 OR release_assets.github_url IS DISTINCT FROM EXCLUDED.github_url OR release_assets.size_bytes IS DISTINCT FROM EXCLUDED.size_bytes THEN NULL ELSE release_assets.r2_key END,
 r2_etag=CASE WHEN $8 OR release_assets.github_url IS DISTINCT FROM EXCLUDED.github_url OR release_assets.size_bytes IS DISTINCT FROM EXCLUDED.size_bytes THEN NULL ELSE release_assets.r2_etag END,
 synced_at=CASE WHEN $8 OR release_assets.github_url IS DISTINCT FROM EXCLUDED.github_url OR release_assets.size_bytes IS DISTINCT FROM EXCLUDED.size_bytes THEN NULL ELSE release_assets.synced_at END,
 github_url=$6,size_bytes=$7,updated_at=now() RETURNING coalesce(r2_key,'')`, a.ID, r.ID, a.Platform, a.Arch, a.Filename, a.URL, a.Size, stale).Scan(&a.Key)
			if err != nil {
				return err
			}
			activeIDs = append(activeIDs, a.ID)
		}
	}
	if len(activeIDs) > 0 {
		if _, err = tx.Exec("UPDATE release_assets SET sync_status='removed',updated_at=now() WHERE sync_status<>'removed' AND NOT (id::text = ANY($1))", pq.Array(activeIDs)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func stats(w http.ResponseWriter, c *Catalog) {
	counts := map[string]int64{}
	byRelease := map[string]int64{}
	if db == nil {
		for _, r := range c.Releases {
			for _, a := range r.Assets {
				counts[a.ID] = a.Count
				byRelease[r.ID] += a.Count
			}
		}
	} else {
		rows, err := db.Query("SELECT a.id,a.release_id,count(*) FROM download_logs d JOIN release_assets a ON a.id=d.asset_id GROUP BY a.id,a.release_id")
		if err != nil {
			http.Error(w, "stats unavailable", 503)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id, releaseID string
			var count int64
			if rows.Scan(&id, &releaseID, &count) != nil {
				http.Error(w, "stats unavailable", 503)
				return
			}
			counts[id] = count
			byRelease[releaseID] += count
		}
		if rows.Err() != nil {
			http.Error(w, "stats unavailable", 503)
			return
		}
	}
	var total int64
	items := []object{}
	for id, n := range counts {
		total += n
		items = append(items, object{"asset_id": id, "count": n})
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, object{"total": total, "per_release": byRelease, "per_asset": items})
}

func mirrorAssets(tag string, data []byte, transfer func(string, Asset) error) (string, error) {
	var failures []error
	mirrored, skipped := 0, 0
	progress(func(p *syncProgress) {
		p.Stage = "mirror"
		for _, rel := range catalog.Load().Releases {
			if tag == "" || rel.Tag == tag {
				p.Total += len(rel.Assets)
			}
		}
	})
	for _, r := range catalog.Load().Releases {
		if tag != "" && tag != r.Tag {
			continue
		}
		for _, a := range r.Assets {
			if a.Key != "" {
				skipped++
				progress(func(p *syncProgress) { p.Skipped++; p.Completed++ })
				continue
			}
			var err error
			for attempt := 1; attempt <= 3; attempt++ {
				progress(func(p *syncProgress) { p.File = a.Filename; p.Size = a.Size; p.Bytes = 0; p.Attempt = attempt })
				if err = transfer(r.ID, a); err == nil {
					break
				}
			}
			if err != nil {
				failures = append(failures, fmt.Errorf("%s failed", a.Filename))
				progress(func(p *syncProgress) { p.Failed = append(p.Failed, a.Filename) })
			} else {
				mirrored++
			}
			progress(func(p *syncProgress) { p.Completed++; p.File = ""; p.Bytes = 0; p.Size = 0 })
		}
	}
	progress(func(p *syncProgress) { p.Stage = "finalize" })
	if err := publish(data); err != nil {
		failures = append(failures, err)
	}
	if len(failures) > 0 {
		return "", errors.Join(failures...)
	}
	return fmt.Sprintf("mirrored %d, skipped %d", mirrored, skipped), nil
}

func mirrorKey(id string, a Asset) string {
	prefix := "releases/" + id + "/"
	if digest, ok := strings.CutPrefix(a.Digest, "sha256:"); ok && len(digest) == 64 {
		if _, err := hex.DecodeString(digest); err == nil {
			prefix += "sha256/" + digest + "/"
		}
	}
	return prefix + a.Filename
}

// Older mirrors have no digest in their key. Compare the upstream asset's
// modification time to the actual upload time, not the release publication date.
func staleMirror(id string, a Asset, key string, synced time.Time) bool {
	if key == "" {
		return false
	}
	if strings.HasPrefix(key, "releases/"+id+"/sha256/") && a.Digest != "" {
		return key != mirrorKey(id, a)
	}
	return !a.Updated.IsZero() && a.Updated.After(synced)
}

func mirrorOne(id string, a Asset) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", a.URL, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errors.New(res.Status)
	}
	if res.ContentLength >= 0 && res.ContentLength != a.Size {
		return errors.New("release asset size changed")
	}
	key := mirrorKey(id, a)
	checksum := sha256.New()
	info, err := store.PutObject(ctx, bucket, key, io.TeeReader(res.Body, io.MultiWriter(progressWriter{}, checksum)), a.Size, minio.PutObjectOptions{ContentType: "application/octet-stream"})
	if err != nil {
		return err
	}
	if info.Size != a.Size || (a.Digest != "" && "sha256:"+hex.EncodeToString(checksum.Sum(nil)) != a.Digest) {
		return errors.New("release asset failed integrity check")
	}
	_, err = db.ExecContext(ctx, "UPDATE release_assets SET r2_key=$1,r2_etag=$2,sync_status='ready',synced_at=now() WHERE id=$3", key, info.ETag, a.ID)
	return err
}
