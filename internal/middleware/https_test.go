package middleware

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireHTTPS(t *testing.T) {
	SetTrustedProxies([]string{"127.0.0.1/32"})
	defer SetTrustedProxies(nil)

	h := RequireHTTPS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	tests := []struct {
		name       string
		path       string
		remote     string
		proto      string
		tls        bool
		wantStatus int
		wantLoc    string
	}{
		{"http redirected", "/app?x=1", "192.0.2.1:1234", "", false, http.StatusPermanentRedirect, "https://example.com/app?x=1"},
		{"untrusted XFP ignored", "/app", "192.0.2.1:1234", "https", false, http.StatusPermanentRedirect, "https://example.com/app"},
		{"trusted XFP honored", "/app", "127.0.0.1:1234", "https", false, http.StatusOK, ""},
		{"health probe exempt", "/healthz", "192.0.2.1:1234", "", false, http.StatusOK, ""},
		{"ready probe exempt", "/readyz", "192.0.2.1:1234", "", false, http.StatusOK, ""},
		{"direct TLS", "/app", "192.0.2.1:1234", "", true, http.StatusOK, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "http://example.com"+tc.path, nil)
			r.RemoteAddr = tc.remote
			if tc.proto != "" {
				r.Header.Set("X-Forwarded-Proto", tc.proto)
			}
			if tc.tls {
				r.TLS = &tls.ConnectionState{}
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tc.wantStatus)
			}
			if got := w.Header().Get("Location"); got != tc.wantLoc {
				t.Fatalf("Location = %q, want %q", got, tc.wantLoc)
			}
		})
	}
}
