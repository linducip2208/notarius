// HTTP end-to-end deed lifecycle: draft content/hash -> approve (witnesses +
// number + repertorium) -> internal signature -> archive -> PDF.
package integration

import (
	"encoding/base64"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"

	"notaryos/internal/app"
	"notaryos/internal/config"
	"notaryos/internal/deeds"
	"notaryos/internal/docengine"
	"notaryos/internal/users"
)

func TestDeedLifecycleHTTP(t *testing.T) {
	t.Setenv("NOTARYOS_FIELD_KEY", base64.StdEncoding.EncodeToString([]byte("01234567890123456789012345678901")))
	clean(t)
	office := seedOffice(t)
	if _, err := users.NewStore(db).Create(&office, "notary", "Notaris Lifecycle", "notarylife@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	ds := deeds.NewStore(db)
	deedID, err := ds.CreateDraft(office, nil, "Akta E2E Lifecycle", "Other", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	body := "Isi akta yang cukup panjang untuk lolos gerbang minimal lima puluh karakter pada pengesahan notaris."
	if _, err := db.Exec(`UPDATE deed_drafts SET status='IN_REVIEW', content=?, content_hash=? WHERE id=?`,
		body, docengine.VersionHash(body, nil), deedID); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_deed", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	srv := httptest.NewServer(a.Router())
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {"notarylife@t.id"}, "password": {"Rahasia123"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login: %d", resp.StatusCode)
	}
	if resp, err := cl.Get(srv.URL + "/deeds/" + itoa(deedID)); err != nil {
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
	post := func(path string, values url.Values) int {
		values.Set("csrf", csrf)
		resp, err := cl.PostForm(srv.URL+path, values)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := post("/deeds/"+itoa(deedID)+"/approve", url.Values{
		"number": {"E2E/2026/001"}, "witness1": {"Saksi Satu"}, "witness2": {"Saksi Dua"},
		"read_place": {"Kantor"}, "renvoi_note": {"dibacakan"},
	}); code != http.StatusSeeOther {
		t.Fatalf("approve: %d", code)
	}
	var status, number string
	var rep int
	if err := db.QueryRow(`SELECT status, COALESCE(number,'') FROM deed_drafts WHERE id=?`, deedID).Scan(&status, &number); err != nil {
		t.Fatal(err)
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM repertorium WHERE deed_id=?`, deedID).Scan(&rep)
	if status != "APPROVED" || number != "E2E/2026/001" || rep != 1 {
		t.Fatalf("approval inconsistent: status=%s number=%s repertorium=%d", status, number, rep)
	}
	if code := post("/deeds/"+itoa(deedID)+"/sign", url.Values{"note": {"internal"}}); code != http.StatusSeeOther {
		t.Fatalf("sign: %d", code)
	}
	if err := db.QueryRow(`SELECT status FROM deed_drafts WHERE id=?`, deedID).Scan(&status); err != nil || status != "SIGNED" {
		t.Fatalf("sign status=%s err=%v", status, err)
	}
	if code := post("/deeds/"+itoa(deedID)+"/archive", url.Values{}); code != http.StatusSeeOther {
		t.Fatalf("archive: %d", code)
	}
	if err := db.QueryRow(`SELECT status FROM deed_drafts WHERE id=?`, deedID).Scan(&status); err != nil || status != "ARCHIVED" {
		t.Fatalf("archive status=%s err=%v", status, err)
	}
	resp, err = cl.Get(srv.URL + "/deeds/" + itoa(deedID) + "/pdf")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("pdf: %d", resp.StatusCode)
	}
}
