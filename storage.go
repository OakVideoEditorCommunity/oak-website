package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"net/url"
	"time"

	_ "github.com/lib/pq"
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
func persist(c *Catalog) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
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
			err = tx.QueryRow("SELECT id FROM release_assets WHERE release_id=$1 AND filename=$2 LIMIT 1", r.ID, a.Filename).Scan(&a.ID)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			err = tx.QueryRow(`INSERT INTO release_assets(id,release_id,platform,arch,filename,github_url,size_bytes,sync_status)
 VALUES ($1,$2,$3,$4,$5,$6,$7,'ready') ON CONFLICT(id) DO UPDATE SET platform=$3,arch=$4,github_url=$6,size_bytes=$7,updated_at=now() RETURNING coalesce(r2_key,'')`, a.ID, r.ID, a.Platform, a.Arch, a.Filename, a.URL, a.Size).Scan(&a.Key)
			if err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func stats(w http.ResponseWriter, c *Catalog) {
	counts := map[string]int64{}
	if db == nil {
		for _, r := range c.Releases {
			for _, a := range r.Assets {
				counts[a.ID] = a.Count
			}
		}
	} else {
		rows, err := db.Query("SELECT asset_id,count(*) FROM download_logs GROUP BY asset_id")
		if err != nil {
			http.Error(w, "stats unavailable", 503)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var id string
			var count int64
			if rows.Scan(&id, &count) == nil {
				counts[id] = count
			}
		}
	}
	var total int64
	items := []object{}
	for id, n := range counts {
		total += n
		items = append(items, object{"asset_id": id, "count": n})
	}
	respond(w, object{"total": total, "per_asset": items})
}

func mirrorAssets(tag string, data []byte) error {
	var failures []error
	for _, r := range catalog.Load().Releases {
		if tag != "" && tag != r.Tag {
			continue
		}
		for _, a := range r.Assets {
			if a.Key != "" {
				continue
			}
			var err error
			for range 3 {
				if err = mirrorOne(r.ID, a); err == nil {
					break
				}
			}
			if err != nil {
				failures = append(failures, fmt.Errorf("%s failed", a.Filename))
			}
		}
	}
	return errors.Join(append(failures, publish(data))...)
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
	key := "releases/" + id + "/" + a.Filename
	info, err := store.PutObject(ctx, bucket, key, res.Body, a.Size, minio.PutObjectOptions{ContentType: "application/octet-stream"})
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "UPDATE release_assets SET r2_key=$1,r2_etag=$2,sync_status='ready',synced_at=now() WHERE id=$3", key, info.ETag, a.ID)
	return err
}
