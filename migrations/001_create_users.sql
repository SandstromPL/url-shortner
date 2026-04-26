-- Enable pgcrypto for gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
  id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  email        TEXT        UNIQUE NOT NULL,
  password     TEXT        NOT NULL,             -- bcrypt hash
  created_at   TIMESTAMP   NOT NULL DEFAULT NOW()
);
