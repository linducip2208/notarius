package app

import (
	"crypto/rand"
	"encoding/hex"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

// attachmentDisposition builds a safe Content-Disposition header. User
// filenames may contain quotes or control characters; mime.FormatMediaType
// quotes/escapes them instead of concatenating raw header values.
func attachmentDisposition(name string) string {
	name = filepath.Base(strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(name, "\r", " "), "\n", " ")))
	if name == "" || name == "." || name == string(filepath.Separator) {
		name = "unduhan"
	}
	return mime.FormatMediaType("attachment", map[string]string{"filename": name})
}

// localRedirect returns raw when it is a same-origin absolute path, otherwise
// fallback. Prevents open redirects through the Referer header.
func localRedirect(raw, fallback string) string {
	if raw == "" {
		return fallback
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host != "" || u.Scheme != "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") {
		return fallback
	}
	return u.RequestURI()
}

// newIdemKey returns a random idempotency key for one rendered payment form.
func newIdemKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

// capRequestBody puts a hard byte ceiling on multipart/form bodies before
// ParseMultipartForm. ParseMultipartForm's argument limits in-memory parts;
// MaxBytesReader also stops oversized bodies from being spooled to disk.
func capRequestBody(w http.ResponseWriter, r *http.Request, max int64) {
	if max > 0 {
		r.Body = http.MaxBytesReader(w, r.Body, max)
	}
}

// setDownloadHeaders applies the common safe headers for private downloads.
func setDownloadHeaders(w http.ResponseWriter, contentType, name string) {
	if contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", attachmentDisposition(name))
}
