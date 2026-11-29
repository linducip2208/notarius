// Session-token-at-rest tests. New sessions must never store the bearer
// token in plaintext; legacy rows must rotate on first use without a mass
// logout of the whole install.
package integration

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"notaryos/internal/auth"
	"notaryos/internal/users"
)

func digest(raw string) string {
	s := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(s[:])
}

func TestNewSessionStoresOnlyDigest(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	uid, err := users.NewStore(db).Create(&office, "staff", "Session Staff", "session@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	store := auth.NewSQLStore(db, time.Hour)
	sess, err := store.Create(uid, "staff")
	if err != nil {
		t.Fatal(err)
	}
	var tokenCol, hashCol string
	if err := db.QueryRow(`SELECT token, token_hash FROM sessions WHERE user_id=?`, uid).Scan(&tokenCol, &hashCol); err != nil {
		t.Fatal(err)
	}
	if tokenCol == sess.Token || hashCol == sess.Token {
		t.Fatal("raw bearer token must never be stored in MySQL")
	}
	if tokenCol != digest(sess.Token) || hashCol != digest(sess.Token) {
		t.Fatalf("stored digest mismatch: token=%q hash=%q", tokenCol, hashCol)
	}
	got, ok := store.Get(sess.Token)
	if !ok || got.UserID != uid || got.Role != "staff" {
		t.Fatalf("valid hashed session rejected: %+v %v", got, ok)
	}
	// A database leak gives the digest; it must not work as a cookie token.
	if _, ok := store.Get(digest(sess.Token)); ok {
		t.Fatal("digest must not be accepted as a bearer token")
	}
	store.Revoke(sess.Token)
	if _, ok := store.Get(sess.Token); ok {
		t.Fatal("revoked session still valid")
	}
}

func TestLegacyPlaintextSessionRotatesOnUse(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	uid, err := users.NewStore(db).Create(&office, "staff", "Legacy Staff", "legacy@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	legacy := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	if _, err := db.Exec(`INSERT INTO sessions(token, token_hash, user_id, role, expires_at)
		VALUES(?, NULL, ?, 'staff', DATE_ADD(UTC_TIMESTAMP(), INTERVAL 1 HOUR))`, legacy, uid); err != nil {
		t.Fatal(err)
	}
	store := auth.NewSQLStore(db, time.Hour)
	got, ok := store.Get(legacy)
	if !ok || !got.Rotated || got.Token == legacy {
		t.Fatalf("legacy session must rotate, got %+v %v", got, ok)
	}
	var tokenCol, hashCol string
	if err := db.QueryRow(`SELECT token, token_hash FROM sessions WHERE user_id=?`, uid).Scan(&tokenCol, &hashCol); err != nil {
		t.Fatal(err)
	}
	if tokenCol != digest(got.Token) || hashCol != digest(got.Token) {
		t.Fatal("rotated session not persisted as digest")
	}
	if _, ok := store.Get(legacy); ok {
		t.Fatal("old legacy token must be invalid after rotation")
	}
	if _, ok := store.Get(got.Token); !ok {
		t.Fatal("new rotated token must work")
	}
}

func TestExpiredSessionIsRejectedAndRemoved(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	uid, err := users.NewStore(db).Create(&office, "staff", "Expired", "expired@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	store := auth.NewSQLStore(db, time.Hour)
	sess, err := store.Create(uid, "staff")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE sessions SET expires_at=DATE_SUB(UTC_TIMESTAMP(), INTERVAL 1 MINUTE) WHERE token_hash=?`, digest(sess.Token)); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Get(sess.Token); ok {
		t.Fatal("expired session must be rejected")
	}
	var n int
	_ = db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE token_hash=?`, digest(sess.Token)).Scan(&n)
	if n != 0 {
		t.Fatal("expired session row should be deleted")
	}
}
