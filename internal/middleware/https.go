package middleware

import (
	"net/http"
	"net/url"
	"strings"
)

// RequireHTTPS redirects plaintext requests to https when FORCE_HTTPS=true.
// X-Forwarded-Proto is honored ONLY from a configured trusted proxy, so a
// client cannot spoof the header to bypass the redirect. Health probes are
// exempt because load balancers usually call them over plain HTTP.
func RequireHTTPS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS != nil || r.URL.Scheme == "https" {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r)
			return
		}
		proto := "http"
		if fromTrustedProxy(r) {
			if v := r.Header.Get("X-Forwarded-Proto"); v != "" {
				proto = strings.ToLower(strings.TrimSpace(strings.Split(v, ",")[0]))
			}
		}
		if proto == "https" || r.Host == "" {
			next.ServeHTTP(w, r)
			return
		}
		target := url.URL{Scheme: "https", Host: r.Host, Path: r.URL.Path, RawQuery: r.URL.RawQuery}
		http.Redirect(w, r, target.String(), http.StatusPermanentRedirect)
	})
}
