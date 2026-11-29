// HTTP-level tenant isolation: every ID in a URL/body must still resolve
// through the caller's office scope. This complements the store-level tests.
package integration

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"notaryos/internal/app"
	"notaryos/internal/config"
	"notaryos/internal/deeds"
	"notaryos/internal/finance"
	"notaryos/internal/requests"
	"notaryos/internal/users"
)

func TestCrossTenantHTTPObjectAccessDenied(t *testing.T) {
	clean(t)
	officeA, officeB := seedOffice(t), seedOffice(t)
	clientA := seedClient(t, officeA, "Klien A")
	clientB := seedClient(t, officeB, "Klien B Rahasia")
	rs := requests.NewStore(db)
	reqB, err := rs.Create(officeB, clientB, firstServiceID(t), "Permohonan Rahasia B", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := rs.Move(officeB, reqB, "SUBMITTED", nil, ""); err != nil {
		t.Fatal(err)
	}
	ds := deeds.NewStore(db)
	deedB, err := ds.CreateDraft(officeB, &reqB, "Akta Rahasia B", "Other", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE deed_drafts SET status='IN_REVIEW', content=REPEAT('isi rahasia ', 20) WHERE id=?`, deedB); err != nil {
		t.Fatal(err)
	}
	fs := finance.NewStore(db)
	invB, err := fs.CreateInvoice(officeB, clientB, nil, "INV-RAHASIA-B", []finance.Line{
		{Description: "Jasa", Qty: 1, UnitPrice: 1000000},
	}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	res, err := db.Exec(`INSERT INTO files(office_id, owner_type, owner_id, ref, original_name, mime, size_bytes, sha256, confidentiality)
		VALUES(?, 'client', ?, 'tenant-b/ref', 'rahasia-b.pdf', 'application/pdf', 10, 'b', 'RESTRICTED')`, officeB, clientB)
	if err != nil {
		t.Fatal(err)
	}
	fileB, _ := res.LastInsertId()

	us := users.NewStore(db)
	if _, err := us.Create(&officeA, "notary", "Notaris A", "notary-a@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_tenant", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Router())
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {"notary-a@t.id"}, "password": {"Rahasia123"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login failed: %d", resp.StatusCode)
	}
	// Prime CSRF cookie on an allowed page.
	if resp, err := cl.Get(srv.URL + "/app"); err != nil {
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
		t.Fatal("csrf token missing")
	}

	reads := []struct {
		url  string
		want int
	}{
		{"/clients/" + itoa(clientB), http.StatusNotFound},
		{"/requests/" + itoa(reqB), http.StatusNotFound},
		{"/deeds/" + itoa(deedB), http.StatusNotFound},
		{"/deeds/" + itoa(deedB) + "/pdf", http.StatusForbidden},
		{"/files/" + itoa(fileB), http.StatusNotFound},
		{"/documents/" + itoa(fileB), http.StatusNotFound},
		{"/invoices/" + itoa(invB) + "/receipt", http.StatusNotFound},
	}
	for _, tc := range reads {
		resp, err := cl.Get(srv.URL + tc.url)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Fatalf("GET %s = %d, want %d", tc.url, resp.StatusCode, tc.want)
		}
	}

	posts := []struct {
		url  string
		form url.Values
	}{
		{"/requests/" + itoa(reqB) + "/move", url.Values{"to": {"COMPLETED"}, "note": {"tenant-probe"}, "csrf": {csrf}}},
		{"/deeds/" + itoa(deedB) + "/approve", url.Values{"number": {"HACK-B"}, "witness1": {"A"}, "witness2": {"B"}, "read_place": {"X"}, "csrf": {csrf}}},
		{"/documents/" + itoa(fileB) + "/meta", url.Values{"display_name": {"hacked"}, "confidentiality": {"PUBLIC"}, "csrf": {csrf}}},
	}
	for _, tc := range posts {
		resp, err := cl.PostForm(srv.URL+tc.url, tc.form)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode < 400 || resp.StatusCode >= 500 {
			t.Fatalf("cross-tenant POST %s accepted with %d", tc.url, resp.StatusCode)
		}
	}

	// State must be untouched in office B.
	var reqStatus, deedStatus, conf string
	if err := db.QueryRow(`SELECT status FROM service_requests WHERE id=?`, reqB).Scan(&reqStatus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT status FROM deed_drafts WHERE id=?`, deedB).Scan(&deedStatus); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT confidentiality FROM files WHERE id=?`, fileB).Scan(&conf); err != nil {
		t.Fatal(err)
	}
	if reqStatus != "SUBMITTED" || deedStatus != "IN_REVIEW" || conf != "RESTRICTED" {
		t.Fatalf("cross-tenant mutation leaked: req=%s deed=%s conf=%s", reqStatus, deedStatus, conf)
	}

	// Search and export must not reveal office B.
	if resp, err := cl.Get(srv.URL + "/clients?q=Rahasia"); err != nil {
		t.Fatal(err)
	} else {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if strings.Contains(string(body), "Klien B Rahasia") {
			t.Fatal("client search leaked another office")
		}
	}
	if resp, err := cl.Get(srv.URL + "/clients/export?q=Rahasia"); err != nil {
		t.Fatal(err)
	} else {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if strings.Contains(string(body), "Klien B Rahasia") {
			t.Fatal("client export leaked another office")
		}
	}
	_ = clientA
}
