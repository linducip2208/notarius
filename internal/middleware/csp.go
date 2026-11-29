package middleware

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"strings"
)

// cspWriter buffers HTML so every <script> element can receive a fresh nonce.
// Non-HTML responses pass through untouched (downloads, JSON, metrics).
type cspWriter struct {
	http.ResponseWriter
	status   int
	nonce    string
	buf      bytes.Buffer
	inject   bool
	decided  bool
	finished bool
}

func (w *cspWriter) WriteHeader(code int) {
	if w.decided {
		return
	}
	w.decided = true
	w.status = code
	ct := strings.ToLower(w.Header().Get("Content-Type"))
	if strings.Contains(ct, "text/html") {
		w.inject = true
		return
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *cspWriter) Write(p []byte) (int, error) {
	if !w.decided {
		w.WriteHeader(http.StatusOK)
	}
	if w.inject {
		return w.buf.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

// finish must be called after the handler returns.
func (w *cspWriter) finish() {
	if w.finished {
		return
	}
	w.finished = true
	if !w.inject {
		return
	}
	body := bytes.ReplaceAll(w.buf.Bytes(), []byte("<script"), []byte(`<script nonce="`+w.nonce+`"`))
	w.Header().Del("Content-Length")
	w.ResponseWriter.WriteHeader(w.status)
	_, _ = w.ResponseWriter.Write(body)
}

// CSPNonce issues a cryptographically random nonce per response and injects it
// into every script element. This removes script-src 'unsafe-inline' while
// keeping the existing server-rendered templates and JSON-LD blocks working.
func CSPNonce(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := make([]byte, 18)
		if _, err := rand.Read(raw); err != nil {
			http.Error(w, "security nonce unavailable", http.StatusInternalServerError)
			return
		}
		nonce := base64.RawURLEncoding.EncodeToString(raw)
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; "+
				"style-src 'self' 'unsafe-inline'; "+
				"script-src 'self' 'nonce-"+nonce+"'; "+
				"script-src-attr 'none'; "+
				"img-src 'self' data:; font-src 'self' data:; "+
				"object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'")
		cw := &cspWriter{ResponseWriter: w, nonce: nonce, status: http.StatusOK}
		next.ServeHTTP(cw, r)
		cw.finish()
	})
}
