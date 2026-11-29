// Worker single-flight and shutdown tests.
package integration

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"notaryos/internal/app"
	"notaryos/internal/config"
	"notaryos/internal/users"
)

func TestManualReminderRespectsCrossInstanceLock(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	if _, err := users.NewStore(db).Create(&office, "office_admin", "Reminder Admin", "reminder@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_worker", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	srv := httptest.NewServer(a.Router())
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {"reminder@t.id"}, "password": {"Rahasia123"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login failed: %d", resp.StatusCode)
	}
	if resp, err := cl.Get(srv.URL + "/tasks"); err != nil {
		t.Fatal(err)
	} else {
		resp.Body.Close()
	}
	var csrf string
	for _, c := range jar.Cookies(mustURL(t, srv.URL)) {
		if c.Name == cfg.SessionName+"_csrf" {
			csrf = c.Value
		}
	}
	if csrf == "" {
		t.Fatal("csrf missing")
	}

	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var got int
	if err := conn.QueryRowContext(ctx, `SELECT GET_LOCK('notaryos_reminders', 0)`).Scan(&got); err != nil || got != 1 {
		t.Fatalf("could not hold test lock: %v %d", err, got)
	}
	defer conn.ExecContext(context.Background(), `SELECT RELEASE_LOCK('notaryos_reminders')`)

	resp, err = cl.PostForm(srv.URL+"/reminders/run", url.Values{"csrf": {csrf}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("locked reminder should return 409, got %d", resp.StatusCode)
	}
	if _, err := conn.ExecContext(ctx, `SELECT RELEASE_LOCK('notaryos_reminders')`); err != nil {
		t.Fatal(err)
	}
	// Give the lock release a moment; GET_LOCK release is synchronous.
	time.Sleep(10 * time.Millisecond)
	resp, err = cl.PostForm(srv.URL+"/reminders/run", url.Values{"csrf": {csrf}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("unlocked reminder should succeed, got %d", resp.StatusCode)
	}
}
