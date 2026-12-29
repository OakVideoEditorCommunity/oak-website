CREATE TABLE IF NOT EXISTS releases (
 id uuid PRIMARY KEY, version text UNIQUE NOT NULL, tag_name text NOT NULL, release_notes text,
 is_prerelease boolean NOT NULL, published_at timestamptz,
 created_at timestamptz DEFAULT now(), updated_at timestamptz DEFAULT now()
);
CREATE TABLE IF NOT EXISTS release_assets (
 id uuid PRIMARY KEY,release_id uuid REFERENCES releases(id) ON DELETE CASCADE,
 platform text NOT NULL,arch text,filename text NOT NULL,github_url text NOT NULL,
 r2_key text,r2_etag text,size_bytes bigint,sync_status text NOT NULL,synced_at timestamptz,
 created_at timestamptz DEFAULT now(),updated_at timestamptz DEFAULT now()
);
CREATE TABLE IF NOT EXISTS download_logs (
 id uuid PRIMARY KEY,asset_id uuid REFERENCES release_assets(id) ON DELETE CASCADE,
 ip text,user_agent text,created_at timestamptz DEFAULT now()
);
CREATE TABLE IF NOT EXISTS bug_reports (
 id uuid PRIMARY KEY,title text NOT NULL,app_version text NOT NULL,content text NOT NULL,email text,
 screenshot_key text,screenshot_filename text,log_key text,log_filename text,created_at timestamptz DEFAULT now()
);

CREATE TABLE IF NOT EXISTS site_admins (
 username text PRIMARY KEY,
 password_hash text NOT NULL,
 disabled boolean NOT NULL DEFAULT false,
 revision bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS announcements (
 id uuid PRIMARY KEY,
 title text NOT NULL, body text NOT NULL,
 title_en text NOT NULL, body_en text NOT NULL,
 published_at timestamptz,
 updated_at timestamptz NOT NULL,
 editor text NOT NULL,
 revision bigint NOT NULL
);
CREATE INDEX IF NOT EXISTS announcement_dates ON announcements(published_at DESC);

-- Older reports predate structured environment and contact details.
ALTER TABLE bug_reports
 ADD COLUMN IF NOT EXISTS contact text,
 ADD COLUMN IF NOT EXISTS os text,
 ADD COLUMN IF NOT EXISTS cpu text,
 ADD COLUMN IF NOT EXISTS gpu text,
 ADD COLUMN IF NOT EXISTS ram text,
 ADD COLUMN IF NOT EXISTS steps text,
 ADD COLUMN IF NOT EXISTS expected text;
