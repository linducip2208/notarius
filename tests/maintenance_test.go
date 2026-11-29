// Retention maintenance: the hourly worker must remove pre-038 plaintext
// sessions that were never reused, keep hashed sessions and fresh legacy rows,
// and prune only old brute-force history.
package integration

import (
	"io"
	"log/slog"
	"testing"

	"notaryos/internal/app"
	"notaryos/internal/config"
	"notaryos/internal/users"
)

func TestMaintenancePurgesOnlyStaleLegacyRows(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	uid, err := users.NewStore(db).Create(&office, "staff", "Maintenance Staff", "maint@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	staleLegacy := "1111111111111111111111111111111111111111111111111111111111111111"
	freshLegacy := "2222222222222222222222222222222222222222222222222222222222222222"
	hashed := "3333333333333333333333333333333333333333333333333333333333333333"
	insert := func(token string, hash any, createdAgo string) {
		if _, err := db.Exec(`INSERT INTO sessions(token, token_hash, user_id, role, expires_at, created_at)
			VALUES(?, ?, ?, 'staff', DATE_ADD(UTC_TIMESTAMP(), INTERVAL 1 HOUR), DATE_SUB(UTC_TIMESTAMP(), INTERVAL `+createdAgo+`))`,
			token, hash, uid); err != nil {
			t.Fatal(err)
		}
	}
	insert(staleLegacy, nil, "48 HOUR")
	insert(freshLegacy, nil, "1 HOUR")
	insert(hashed, digest("some-raw-token"), "48 HOUR")
	// Brute-force history: only the >30 day rows are pruned.
	if _, err := db.Exec(`INSERT INTO login_attempts(email, ip, success, created_at)
		VALUES('old@t.id','127.0.0.1',0,DATE_SUB(UTC_TIMESTAMP(), INTERVAL 31 DAY)),
		      ('new@t.id','127.0.0.1',0,UTC_TIMESTAMP())`); err != nil {
		t.Fatal(err)
	}

	a, err := app.New(config.Config{SessionName: "t_maint", StorageDir: t.TempDir()}, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.RunMaintenance()

	count := func(q string, args ...any) int {
		var n int
		if err := db.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM sessions WHERE token=?`, staleLegacy); n != 0 {
		t.Fatalf("stale plaintext session survived maintenance: %d", n)
	}
	if n := count(`SELECT COUNT(*) FROM sessions WHERE token=?`, freshLegacy); n != 1 {
		t.Fatal("fresh legacy session must survive (it still rotates on use)")
	}
	if n := count(`SELECT COUNT(*) FROM sessions WHERE token=?`, hashed); n != 1 {
		t.Fatal("hashed session must never be removed by the legacy cleanup")
	}
	if n := count(`SELECT COUNT(*) FROM login_attempts WHERE email='old@t.id'`); n != 0 {
		t.Fatal("31-day-old brute-force row should be pruned")
	}
	if n := count(`SELECT COUNT(*) FROM login_attempts WHERE email='new@t.id'`); n != 1 {
		t.Fatal("recent brute-force row must be kept")
	}
}
