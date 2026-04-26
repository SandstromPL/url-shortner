CREATE TABLE IF NOT EXISTS links (
  id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  code         TEXT        UNIQUE NOT NULL,       -- short code e.g. "aZ91Kx"
  long_url     TEXT        NOT NULL,
  expires_at   TIMESTAMP,                         -- NULL = never expires
  is_active    BOOLEAN     NOT NULL DEFAULT TRUE,
  click_count  INT         NOT NULL DEFAULT 0,
  created_at   TIMESTAMP   NOT NULL DEFAULT NOW()
);

-- This index is critical: every redirect does WHERE code = ?
-- Without it PostgreSQL scans the full table on every request
CREATE UNIQUE INDEX IF NOT EXISTS idx_links_code ON links(code);
