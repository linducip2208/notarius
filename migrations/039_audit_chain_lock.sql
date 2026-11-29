-- 039_audit_chain_lock.sql — stable row used to serialize audit hash-chain
-- appends across concurrent requests and multiple app instances. Applying the
-- migration creates the singleton row; no user data is touched.
CREATE TABLE IF NOT EXISTS audit_chain_lock (
  id TINYINT UNSIGNED NOT NULL PRIMARY KEY
);

INSERT IGNORE INTO audit_chain_lock(id) VALUES (1);
