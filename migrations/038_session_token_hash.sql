-- 038_session_token_hash.sql — session bearer tokens are no longer stored
-- in plaintext. New sessions put SHA-256(token) in token_hash and also in the
-- legacy token PRIMARY KEY column (which is NOT NULL). Legacy rows keep
-- token_hash NULL and are upgraded+rotated on first use by internal/auth.
--
-- Rollout: deploy this migration with the application code; existing sessions
-- continue to work through the controlled fallback and receive a new cookie
-- on their next request. Expired legacy rows are removed by the hourly cleanup.
ALTER TABLE sessions
  ADD COLUMN token_hash CHAR(64) NULL;

ALTER TABLE sessions
  ADD UNIQUE KEY uq_sessions_token_hash (token_hash);
