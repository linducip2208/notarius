package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// trustedNets holds CIDR/IP ranges whose X-Forwarded-For we honor.
// Default: trust none — XFF from untrusted sources is ignored (anti-spoof).
var (
	trustedMu   sync.RWMutex
	trustedNets []*net.IPNet
	trustedIPs  []net.IP
)

// SetTrustedProxies configures which proxy addresses may set X-Forwarded-For.
// Entries may be CIDR ("127.0.0.1/32", "::1/128") or plain IP ("127.0.0.1").
func SetTrustedProxies(entries []string) {
	trustedMu.Lock()
	defer trustedMu.Unlock()
	trustedNets = nil
	trustedIPs = nil
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if strings.Contains(e, "/") {
			if _, n, err := net.ParseCIDR(e); err == nil {
				trustedNets = append(trustedNets, n)
			}
			continue
		}
		if ip := net.ParseIP(e); ip != nil {
			trustedIPs = append(trustedIPs, ip)
		}
	}
}

func remoteIP(r *http.Request) net.IP {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return net.ParseIP(strings.TrimSpace(host))
}

func isTrustedIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	trustedMu.RLock()
	defer trustedMu.RUnlock()
	for _, t := range trustedIPs {
		if t.Equal(ip) {
			return true
		}
	}
	for _, n := range trustedNets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func fromTrustedProxy(r *http.Request) bool {
	return isTrustedIP(remoteIP(r))
}

// RateLimiter is a simple per-IP token bucket for sensitive endpoints (login).
type RateLimiter struct {
	mu        sync.Mutex
	hits      map[string][]time.Time
	max       int
	window    time.Duration
	lastSweep time.Time
}

func NewRateLimiter(max int, window time.Duration) *RateLimiter {
	return &RateLimiter{hits: map[string][]time.Time{}, max: max, window: window}
}

// clientIP extracts the host part (no port), honoring X-Forwarded-For
// ONLY when the direct peer is an explicitly trusted proxy.
//
// XFF is a chain: "client, proxy1, proxy2". Trusted proxies may APPEND to
// it, so the leftmost value is attacker-controlled. Walk from right to left
// and stop at the first hop that is not a trusted proxy; that hop is the
// real client. This stops rate-limit bypass by forged leftmost entries.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if !fromTrustedProxy(r) {
		return strings.TrimSpace(host)
	}
	chain := []string{}
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		for _, part := range strings.Split(fwd, ",") {
			p := strings.TrimSpace(part)
			if p != "" {
				chain = append(chain, p)
			}
		}
	}
	// The direct peer is the last trusted hop; prefer the nearest untrusted
	// hop to its left. If every entry is trusted, fall back to the peer.
	for i := len(chain) - 1; i >= 0; i-- {
		candidate := strings.TrimSpace(chain[i])
		if net.ParseIP(candidate) == nil {
			continue
		}
		if !isTrustedIP(net.ParseIP(candidate)) {
			return candidate
		}
	}
	return strings.TrimSpace(host)
}

// Limit rejects with 429 when IP exceeds max requests per window.
func (l *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		now := time.Now()
		l.mu.Lock()
		// Without a sweep the per-IP map grows for every scanner/bot forever.
		// Sweep at most once a minute (or when the map is large).
		if now.Sub(l.lastSweep) > time.Minute || len(l.hits) > 4096 {
			for k, list := range l.hits {
				keep := list[:0]
				for _, t := range list {
					if now.Sub(t) < l.window {
						keep = append(keep, t)
					}
				}
				if len(keep) == 0 {
					delete(l.hits, k)
				} else {
					l.hits[k] = keep
				}
			}
			l.lastSweep = now
		}
		recent := l.hits[ip][:0]
		for _, t := range l.hits[ip] {
			if now.Sub(t) < l.window {
				recent = append(recent, t)
			}
		}
		if len(recent) >= l.max {
			l.mu.Unlock()
			http.Error(w, "Terlalu banyak percobaan. Coba lagi nanti.", http.StatusTooManyRequests)
			return
		}
		l.hits[ip] = append(recent, now)
		l.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}
