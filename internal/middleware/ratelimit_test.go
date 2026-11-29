package middleware

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	lim := NewRateLimiter(3, time.Minute)
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	h := lim.Limit(ok)
	codes := []int{}
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("POST", "/login", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
	}
	for i := 0; i < 3; i++ {
		if codes[i] != 200 {
			t.Fatalf("request %d should pass, got %d", i, codes[i])
		}
	}
	if codes[3] != 429 || codes[4] != 429 {
		t.Fatalf("expected 429s, got %v", codes)
	}
	// Different port, same IP → same bucket.
	req := httptest.NewRequest("POST", "/login", nil)
	req.RemoteAddr = "10.0.0.1:9999"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 429 {
		t.Fatal("port must not create a new bucket")
	}
}

func TestClientIPIgnoresForgedLeftmostXFF(t *testing.T) {
	SetTrustedProxies([]string{"10.0.0.5/32"})
	defer SetTrustedProxies(nil)

	r := httptest.NewRequest("POST", "/login", nil)
	r.RemoteAddr = "10.0.0.5:1234"
	// Attacker sends a forged leftmost value; the trusted proxy appends the
	// real peer (203.0.113.9). Rate limiting must use the real peer.
	r.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.9")
	if got := clientIP(r); got != "203.0.113.9" {
		t.Fatalf("clientIP = %q, want rightmost untrusted 203.0.113.9", got)
	}

	r.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.5")
	if got := clientIP(r); got != "203.0.113.9" {
		t.Fatalf("clientIP must skip trusted rightmost proxy, got %q", got)
	}

	// Untrusted peer: XFF is ignored entirely.
	r.RemoteAddr = "198.51.100.7:9"
	r.Header.Set("X-Forwarded-For", "1.1.1.1")
	if got := clientIP(r); got != "198.51.100.7" {
		t.Fatalf("untrusted XFF must be ignored, got %q", got)
	}
}

func TestRateLimiterSweepsStaleIPs(t *testing.T) {
	lim := NewRateLimiter(3, time.Minute)
	now := time.Now()
	lim.lastSweep = now.Add(-2 * time.Minute)
	for i := 0; i < 100; i++ {
		lim.hits[fmt.Sprintf("192.0.2.%d", i)] = []time.Time{now.Add(-2 * time.Minute)}
	}
	h := lim.Limit(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	req := httptest.NewRequest("POST", "/login", nil)
	req.RemoteAddr = "203.0.113.1:1"
	h.ServeHTTP(httptest.NewRecorder(), req)
	if len(lim.hits) > 2 {
		t.Fatalf("stale IP buckets not swept: %d remain", len(lim.hits))
	}
}
