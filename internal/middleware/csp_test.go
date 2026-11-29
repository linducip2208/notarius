package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCSPNonceInjectsAndRemovesUnsafeInlineScript(t *testing.T) {
	h := CSPNonce(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(`<html><script>alert(1)</script><script src="/assets/a.js"></script></html>`))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self' 'nonce-") {
		t.Fatalf("nonce missing from CSP: %s", csp)
	}
	if strings.Contains(csp, "script-src 'self' 'unsafe-inline'") {
		t.Fatalf("script-src still allows unsafe-inline: %s", csp)
	}
	if !strings.Contains(csp, "script-src-attr 'none'") {
		t.Fatalf("attribute handlers are not blocked: %s", csp)
	}
	nonce := strings.Split(strings.Split(csp, "nonce-")[1], "'")[0]
	body := rec.Body.String()
	if strings.Count(body, `nonce="`+nonce+`"`) != 2 {
		t.Fatalf("script tags did not receive the nonce: %s", body)
	}
	if !strings.Contains(body, "alert(1)") {
		t.Fatal("inline script content lost during buffering")
	}
}

func TestCSPNonceLeavesNonHTMLUntouched(t *testing.T) {
	h := CSPNonce(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4 <script>not html</script>"))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/file.pdf", nil))
	if strings.Contains(rec.Body.String(), "nonce=") {
		t.Fatalf("binary response was modified: %q", rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatal("content type changed")
	}
}
