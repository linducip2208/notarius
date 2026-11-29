package users

import (
	"database/sql"
	"errors"
	"strings"

	"notaryos/internal/cryptoxx"
	"notaryos/internal/mfa"
)

const mfaCipherPrefix = "enc:"

// SetMFASecret stores a new TOTP secret encrypted with the field key. A TOTP
// seed is as sensitive as a password: a database leak must not allow an
// attacker to generate valid codes. Plaintext storage is refused.
func (s *Store) SetMFASecret(userID int64, secret string) error {
	key, err := cryptoxx.Key()
	if err != nil {
		return errors.New("kunci enkripsi server belum dikonfigurasi — MFA tidak dapat diaktifkan")
	}
	sealed, err := cryptoxx.Encrypt(key, []byte(secret))
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`UPDATE users SET mfa_secret=? WHERE id=?`, mfaCipherPrefix+sealed, userID)
	return err
}

func decryptMFASecret(stored string) (string, bool) {
	if !strings.HasPrefix(stored, mfaCipherPrefix) {
		// Legacy rows written before encryption was introduced.
		return stored, true
	}
	key, err := cryptoxx.Key()
	if err != nil {
		return "", false
	}
	raw, err := cryptoxx.Decrypt(key, strings.TrimPrefix(stored, mfaCipherPrefix))
	if err != nil {
		return "", false
	}
	return string(raw), true
}

// VerifyMFA checks a TOTP code against the stored secret.
func (s *Store) VerifyMFA(userID int64, code string) bool {
	var secret sql.NullString
	if err := s.db.QueryRow(`SELECT mfa_secret FROM users WHERE id=?`, userID).Scan(&secret); err != nil {
		return false
	}
	if !secret.Valid || secret.String == "" {
		return false
	}
	plain, ok := decryptMFASecret(secret.String)
	if !ok {
		return false
	}
	if mfa.Verify(plain, code, now()) {
		// Opportunistic upgrade of a legacy plaintext seed.
		if !strings.HasPrefix(secret.String, mfaCipherPrefix) {
			_ = s.SetMFASecret(userID, plain)
		}
		return true
	}
	return false
}

// MFAEnabled reports whether the user enrolled TOTP.
func (s *Store) MFAEnabled(userID int64) bool {
	var secret sql.NullString
	if err := s.db.QueryRow(`SELECT mfa_secret FROM users WHERE id=?`, userID).Scan(&secret); err != nil {
		return false
	}
	return secret.Valid && secret.String != ""
}

// LinkClient binds a login to a client record for portal isolation.
func (s *Store) LinkClient(userID, clientID int64) error {
	_, err := s.db.Exec(`INSERT IGNORE INTO user_client_links(user_id, client_id) VALUES(?,?)`, userID, clientID)
	return err
}

// ReplaceClientLink makes clientID the only portal record for userID.
// The composite primary key allows many links per user, which would make
// LinkedClient() ambiguous; the setting UI must replace, not append.
func (s *Store) ReplaceClientLink(userID, clientID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM user_client_links WHERE user_id=?`, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO user_client_links(user_id, client_id) VALUES(?,?)`, userID, clientID); err != nil {
		return err
	}
	return tx.Commit()
}

// LinkedClient returns the client record bound to a portal login (0 = none).
func (s *Store) LinkedClient(userID int64) int64 {
	var id int64
	if err := s.db.QueryRow(`SELECT client_id FROM user_client_links WHERE user_id=? LIMIT 1`, userID).Scan(&id); err != nil {
		return 0
	}
	return id
}
