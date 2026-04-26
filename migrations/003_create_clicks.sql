CREATE TABLE IF NOT EXISTS clicks (
  id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  link_id      UUID        NOT NULL REFERENCES links(id) ON DELETE CASCADE,
  device       TEXT,                              -- "mobile" | "desktop" | "tablet"
  country      TEXT,                              -- reserved for future GeoIP use
  referrer     TEXT,                              -- HTTP Referer header
  ip_hash      TEXT,                              -- hashed IP for privacy
  clicked_at   TIMESTAMP   NOT NULL DEFAULT NOW()
);

-- Index for fast analytics queries per link
CREATE INDEX IF NOT EXISTS idx_clicks_link_id    ON clicks(link_id);
CREATE INDEX IF NOT EXISTS idx_clicks_clicked_at ON clicks(clicked_at);
