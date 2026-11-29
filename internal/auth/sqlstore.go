package auth

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"time"
)

// SessionStore abstracts session persistence. The in-memory Store and the
// SQLStore below are interchangeable; handlers depend only on this interface.
type SessionStore interface {
	Create(userID int64, role string) (Session, error)
	Get(token string) (Session, bool)
	Revoke(token string)
	RevokeAll(userID int64) error
}

// SQLStore persists sessions in MySQL so logins survive restarts and
// work behind multiple app instances (resolves TD-01).
//
// The cookie token is NEVER stored in plaintext for new sessions. MySQL keeps
// SHA-256(token) in token_hash (and in the legacy token PK column, which is
// required to stay NOT NULL). SHA-256 is appropriate here because the token is
// 256 bits of crypto/rand output, not a low-entropy password.
type SQLStore struct {
	db  *sql.DB
	ttl time.Duration
}

func NewSQLStore(db *sql.DB, ttl time.Duration) *SQLStore {
	if ttl <= 0 {
		ttl = 12 * time.Hour
	}
	return &SQLStore{db: db, ttl: ttl}
}

func tokenDigest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *SQLStore) Create(userID int64, role string) (Session, error) {
	tok, err := newToken()
	if err != nil {
		return Session{}, err
	}
	now := time.Now().UTC()
	sess := Session{Token: tok, UserID: userID, Role: role, CreatedAt: now, ExpiresAt: now.Add(s.ttl)}
	h := tokenDigest(tok)
	// token is the legacy PRIMARY KEY (NOT NULL, 64 chars); it now carries
	// the digest, not the bearer token.
	_, err = s.db.Exec(`INSERT INTO sessions(token, token_hash, user_id, role, expires_at) VALUES(?,?,?,?,?)`,
		h, h, userID, role, sess.ExpiresAt)
	if err != nil {
		return Session{}, err
	}
	return sess, nil
}

func (s *SQLStore) Get(token string) (Session, bool) {
	var sess Session
	var uid int64
	var storedRole string
	var expires time.Time
	digest := tokenDigest(token)
	// Re-read the CURRENT role and active flag from users on every request.
	// A session issued before a role downgrade or deactivation must not keep
	// the old privileges for the rest of its 12-hour lifetime.
	err := s.db.QueryRow(`SELECT s.user_id, s.role, r.name, s.expires_at
		FROM sessions s JOIN users u ON u.id=s.user_id JOIN roles r ON r.id=u.role_id
		WHERE s.token_hash=? AND u.is_active=1`, digest).
		Scan(&uid, &storedRole, &sess.Role, &expires)
	if err == sql.ErrNoRows {
		// Backward compatibility for sessions created before migration 038.
		// Consume the plaintext row and immediately replace it with a hashed
		// one, issuing a fresh bearer token through Session.Rotated.
		return s.getLegacyAndRotate(token)
	}
	if err != nil {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token_hash=?`, digest)
		return Session{}, false
	}
	if time.Now().UTC().After(expires) {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token_hash=?`, digest)
		return Session{}, false
	}
	// Sensitive privilege change: rotate the bearer token as well as
	// re-reading the role, so a stolen old cookie stops working.
	if storedRole != sess.Role {
		fresh, err := newToken()
		if err != nil {
			return Session{}, false
		}
		newDigest := tokenDigest(fresh)
		res, err := s.db.Exec(`UPDATE sessions SET token=?, token_hash=?, role=? WHERE token_hash=?`,
			newDigest, newDigest, sess.Role, digest)
		if err != nil {
			return Session{}, false
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return Session{}, false
		}
		sess.Token = fresh
		sess.Rotated = true
	} else {
		sess.Token = token
	}
	sess.UserID = uid
	sess.ExpiresAt = expires
	return sess, true
}

func (s *SQLStore) getLegacyAndRotate(token string) (Session, bool) {
	var sess Session
	var uid int64
	var expires time.Time
	err := s.db.QueryRow(`SELECT s.user_id, r.name, s.expires_at
		FROM sessions s JOIN users u ON u.id=s.user_id JOIN roles r ON r.id=u.role_id
		WHERE s.token=? AND s.token_hash IS NULL AND u.is_active=1`, token).
		Scan(&uid, &sess.Role, &expires)
	if err != nil {
		// Do not delete a live legacy row merely because the user is
		// inactive: the next cleanup handles expiry. Deleting by exact
		// token avoids touching hashed rows.
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token=? AND token_hash IS NULL`, token)
		return Session{}, false
	}
	if time.Now().UTC().After(expires) {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token=? AND token_hash IS NULL`, token)
		return Session{}, false
	}
	fresh, err := newToken()
	if err != nil {
		return Session{}, false
	}
	digest := tokenDigest(fresh)
	res, err := s.db.Exec(`UPDATE sessions SET token=?, token_hash=?, role=? WHERE token=? AND token_hash IS NULL`,
		digest, digest, sess.Role, token)
	if err != nil {
		return Session{}, false
	}
	if n, _ := res.RowsAffected(); n != 1 {
		// Another concurrent request won the rotation; the caller should
		// re-authenticate rather than reuse a token that is no longer live.
		return Session{}, false
	}
	sess.UserID = uid
	sess.Token = fresh
	sess.ExpiresAt = expires
	sess.Rotated = true
	return sess, true
}

func (s *SQLStore) Revoke(token string) {
	digest := tokenDigest(token)
	// token_hash covers new sessions; the second predicate covers legacy
	// plaintext rows during the controlled transition window.
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE token_hash=? OR (token=? AND token_hash IS NULL)`, digest, token)
}

// RevokeAll drops every session for a user (logout everywhere / privilege
// downgrade). It never exposes token material.
func (s *SQLStore) RevokeAll(userID int64) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id=?`, userID)
	return err
}

// Cleanup removes expired rows; call periodically (e.g. daily cron/worker).
func (s *SQLStore) Cleanup() (int64, error) {
	res, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at < UTC_TIMESTAMP()`)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
