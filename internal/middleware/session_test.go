package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"notaryos/internal/auth"
)

type rotateStore struct{ sess auth.Session }

func (s rotateStore) Create(int64, string) (auth.Session, error) { return s.sess, nil }
func (s rotateStore) Get(string) (auth.Session, bool)            { return s.sess, true }
func (s rotateStore) Revoke(string)                              {}
func (s rotateStore) RevokeAll(int64) error                      { return nil }

func TestLoadSessionRefreshesRotatedCookie(t *testing.T) {
	exp := time.Now().Add(time.Hour).UTC()
	store := rotateStore{sess: auth.Session{Token: "new-token", UserID: 4, Role: "staff", ExpiresAt: exp, Rotated: true}}
	h := LoadSession(store, "sess", false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if RoleOf(r) != "staff" {
			t.Fatalf("role missing from context: %q", RoleOf(r))
		}
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/app", nil)
	req.AddCookie(&http.Cookie{Name: "sess", Value: "old-token"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "sess" || cookies[0].Value != "new-token" {
		t.Fatalf("rotated cookie not issued: %+v", cookies)
	}
	if !cookies[0].HttpOnly {
		t.Fatal("rotated cookie must stay HttpOnly")
	}
}

func TestLoadSessionDoesNotRewriteStableCookie(t *testing.T) {
	store := rotateStore{sess: auth.Session{Token: "stable", UserID: 4, Role: "staff", ExpiresAt: time.Now().Add(time.Hour)}}
	h := LoadSession(store, "sess", false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	req := httptest.NewRequest(http.MethodGet, "/app", nil)
	req.AddCookie(&http.Cookie{Name: "sess", Value: "stable"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if len(rec.Result().Cookies()) != 0 {
		t.Fatalf("stable session should not set a new cookie: %+v", rec.Result().Cookies())
	}
}
