// MFA lifecycle over the real HTTP handlers: enroll, logout, second-factor
// challenge, and successful step-up.
package integration

import (
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"notaryos/internal/app"
	"notaryos/internal/config"
	"notaryos/internal/mfa"
	"notaryos/internal/users"
)

func TestMFAEnrollAndLoginChallenge(t *testing.T) {
	t.Setenv("NOTARYOS_FIELD_KEY", base64.StdEncoding.EncodeToString([]byte("01234567890123456789012345678901")))
	clean(t)
	office := seedOffice(t)
	if _, err := users.NewStore(db).Create(&office, "staff", "MFA Staff", "mfa@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_mfa", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	srv := httptest.NewServer(a.Router())
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	login := func(pass string) *http.Response {
		resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {"mfa@t.id"}, "password": {pass}})
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	csrfOf := func(path string) string {
		resp, err := cl.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		_ = body
		for _, c := range jar.Cookies(mustURL(t, srv.URL)) {
			if c.Name == cfg.SessionName+"_csrf" {
				return c.Value
			}
		}
		t.Fatal("csrf missing")
		return ""
	}
	resp := login("Rahasia123")
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("initial login: %d", resp.StatusCode)
	}
	csrf := csrfOf("/mfa")

	secret, err := mfa.NewSecret()
	if err != nil {
		t.Fatal(err)
	}
	code, err := mfa.Code(secret, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	resp, err = cl.PostForm(srv.URL+"/mfa", url.Values{
		"csrf": {csrf}, "secret": {secret}, "code": {code}, "password": {"Rahasia123"},
	})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("MFA enroll failed: %d", resp.StatusCode)
	}
	var stored string
	if err := db.QueryRow(`SELECT mfa_secret FROM users WHERE email='mfa@t.id'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "" || stored == secret || !strings.HasPrefix(stored, "enc:") {
		t.Fatalf("MFA seed must be encrypted at rest, got %q", stored)
	}

	// Logout, then login must stop at the second factor.
	csrf = csrfOf("/app")
	resp, err = cl.PostForm(srv.URL+"/logout", url.Values{"csrf": {csrf}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp = login("Rahasia123")
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/mfa/verify" {
		t.Fatalf("login did not require MFA: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	csrf = csrfOf("/mfa/verify")
	code, _ = mfa.Code(secret, time.Now())
	resp, err = cl.PostForm(srv.URL+"/mfa/verify", url.Values{"csrf": {csrf}, "code": {code}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/app" {
		t.Fatalf("MFA verify failed: %d %s", resp.StatusCode, resp.Header.Get("Location"))
	}
	if resp, err := cl.Get(srv.URL + "/app"); err != nil {
		t.Fatal(err)
	} else {
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("authenticated dashboard after MFA = %d", resp.StatusCode)
		}
	}
}
