// HTTP-level authorization test: proves the DMS mutation guard is enforced
// by the real router/handler, not only by the store layer.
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
	"notaryos/internal/users"
)

func TestDMSMetaMutationRequiresDocManage(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	// One file row is enough; the handler checks office before UPDATE.
	res, err := db.Exec(`INSERT INTO files(office_id, owner_type, owner_id, ref, original_name, mime, size_bytes, sha256)
		VALUES(?, 'client', 0, 'test/ref', 'dokumen.pdf', 'application/pdf', 10, 'x')`, office)
	if err != nil {
		t.Fatal(err)
	}
	fileID, _ := res.LastInsertId()
	res, err = db.Exec(`INSERT INTO files(office_id, owner_type, owner_id, ref, original_name, mime, size_bytes, sha256, confidentiality)
		VALUES(?, 'client', 0, 'test/restricted', 'rahasia.pdf', 'application/pdf', 10, 'y', 'RESTRICTED')`, office)
	if err != nil {
		t.Fatal(err)
	}
	restrictedID, _ := res.LastInsertId()

	us := users.NewStore(db)
	mk := func(role, email string) {
		if _, err := us.Create(&office, role, role, email, "", "Rahasia123"); err != nil {
			t.Fatal(err)
		}
	}
	mk("finance", "finance@t.id")
	mk("auditor", "auditor@t.id")
	mk("staff", "staff@t.id")

	cfg := config.Config{SessionName: "t_sess", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Router())
	defer srv.Close()

	login := func(email string) (*http.Client, string) {
		jar, _ := cookiejar.New(nil)
		cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {email}, "password": {"Rahasia123"}})
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("login %s status %d", email, resp.StatusCode)
		}
		// Render any authenticated page once to obtain the CSRF cookie.
		if resp, err := cl.Get(srv.URL + "/documents/" + itoa(fileID)); err != nil {
			t.Fatal(err)
		} else {
			resp.Body.Close()
		}
		for _, c := range jar.Cookies(mustURL(t, srv.URL)) {
			if c.Name == cfg.SessionName+"_csrf" {
				return cl, c.Value
			}
		}
		t.Fatalf("csrf cookie missing for %s", email)
		return nil, ""
	}
	metaPost := func(email string, id int64) int {
		cl, tok := login(email)
		form := url.Values{"csrf": {tok}, "display_name": {"Ubah"}, "confidentiality": {"PUBLIC"}}
		req, _ := http.NewRequest(http.MethodPost, srv.URL+"/documents/"+itoa(id)+"/meta", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := cl.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if code := metaPost("finance@t.id", fileID); code != http.StatusForbidden {
		t.Fatalf("finance must be forbidden, got %d", code)
	}
	if code := metaPost("auditor@t.id", fileID); code != http.StatusForbidden {
		t.Fatalf("read-only auditor must be forbidden, got %d", code)
	}
	if code := metaPost("staff@t.id", fileID); code != http.StatusSeeOther {
		t.Fatalf("staff with doc.manage must succeed, got %d", code)
	}
	// Staff has doc.manage but no RESTRICTED clearance: cannot declassify.
	if code := metaPost("staff@t.id", restrictedID); code != http.StatusForbidden {
		t.Fatalf("staff must not declassify RESTRICTED, got %d", code)
	}
	var conf string
	if err := db.QueryRow(`SELECT confidentiality FROM files WHERE id=?`, fileID).Scan(&conf); err != nil {
		t.Fatal(err)
	}
	if conf != "PUBLIC" {
		t.Fatalf("staff update did not persist: %q", conf)
	}
}

func TestUserCreateRejectsPrivilegeEscalation(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	us := users.NewStore(db)
	if _, err := us.Create(&office, "office_admin", "Admin", "officeadmin@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_users", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Router())
	defer srv.Close()

	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {"officeadmin@t.id"}, "password": {"Rahasia123"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login status %d", resp.StatusCode)
	}
	if resp, err := cl.Get(srv.URL + "/settings"); err != nil {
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
		t.Fatal("csrf cookie missing")
	}
	create := func(role, email string) int {
		form := url.Values{"csrf": {csrf}, "role": {role}, "name": {"Baru"}, "email": {email}, "password": {"Rahasia123"}}
		resp, err := cl.PostForm(srv.URL+"/users", form)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if code := create("super_admin", "escalate@t.id"); code != http.StatusForbidden {
		t.Fatalf("office_admin must not create super_admin, got %d", code)
	}
	if code := create("notary", "notarynew@t.id"); code != http.StatusForbidden {
		t.Fatalf("office_admin must not create notary, got %d", code)
	}
	if code := create("staff", "staffnew@t.id"); code != http.StatusSeeOther {
		t.Fatalf("office_admin should create staff, got %d", code)
	}
}

func TestWillDeedExportIsNotaryOnly(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	res, err := db.Exec(`INSERT INTO deed_drafts(office_id, title, kind, status, content) VALUES(?, 'Wasiat Rahasia', 'Will', 'DRAFT', 'isi wasiat rahasia yang cukup panjang untuk ekspor pdf')`, office)
	if err != nil {
		t.Fatal(err)
	}
	deedID, _ := res.LastInsertId()
	us := users.NewStore(db)
	if _, err := us.Create(&office, "staff", "Staf", "staffwill@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	if _, err := us.Create(&office, "notary", "Notaris", "notariswill@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_will", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Router())
	defer srv.Close()
	getPDF := func(email string) int {
		jar, _ := cookiejar.New(nil)
		cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {email}, "password": {"Rahasia123"}})
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		resp, err = cl.Get(srv.URL + "/deeds/" + itoa(deedID) + "/pdf")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if code := getPDF("staffwill@t.id"); code != http.StatusForbidden {
		t.Fatalf("staff must not export a will, got %d", code)
	}
	if code := getPDF("notariswill@t.id"); code != http.StatusOK {
		t.Fatalf("notary should export a will, got %d", code)
	}
}

func TestPasswordChangeRevokesSessions(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	us := users.NewStore(db)
	if _, err := us.Create(&office, "office_admin", "Password Admin", "passadmin@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_pass", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	srv := httptest.NewServer(a.Router())
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	login := func(pass string) int {
		resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {"passadmin@t.id"}, "password": {pass}})
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := login("Rahasia123"); code != http.StatusSeeOther {
		t.Fatalf("login failed: %d", code)
	}
	if resp, err := cl.Get(srv.URL + "/settings"); err != nil {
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
	change := func(current, next string) int {
		resp, err := cl.PostForm(srv.URL+"/settings/password", url.Values{
			"csrf": {csrf}, "current": {current}, "new": {next}, "confirm": {next},
		})
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := change("salah-total", "PasswordBaru123!"); code != http.StatusBadRequest {
		t.Fatalf("wrong current password must be rejected, got %d", code)
	}
	if code := change("Rahasia123", "PasswordBaru123!"); code != http.StatusSeeOther {
		t.Fatalf("password change failed: %d", code)
	}
	// Old cookie must be revoked (login required).
	if resp, err := cl.Get(srv.URL + "/app"); err != nil {
		t.Fatal(err)
	} else {
		resp.Body.Close()
		if resp.StatusCode != http.StatusSeeOther {
			t.Fatalf("old session survived password change: %d", resp.StatusCode)
		}
	}
	if _, err := us.Authenticate("passadmin@t.id", "Rahasia123"); err == nil {
		t.Fatal("old password still works")
	}
	if _, err := us.Authenticate("passadmin@t.id", "PasswordBaru123!"); err != nil {
		t.Fatalf("new password does not work: %v", err)
	}
}

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
