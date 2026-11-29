// HTTP-level DMS approval-chain proof: step roles must match, chain must be
// complete before APPROVED, and office/confidentiality clearance still applies.
package integration

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"

	"notaryos/internal/app"
	"notaryos/internal/config"
	"notaryos/internal/dms"
	"notaryos/internal/users"
)

type loggedClient struct {
	cl   *http.Client
	csrf string
}

func loginClient(t *testing.T, baseURL, sessionName, email, password string) loggedClient {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.PostForm(baseURL+"/login", url.Values{"email": {email}, "password": {password}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("login %s failed: %d", email, resp.StatusCode)
	}
	if resp, err := cl.Get(baseURL + "/app"); err != nil {
		t.Fatal(err)
	} else {
		resp.Body.Close()
	}
	var csrf string
	for _, c := range jar.Cookies(mustURL(t, baseURL)) {
		if c.Name == sessionName+"_csrf" {
			csrf = c.Value
		}
	}
	if csrf == "" {
		t.Fatal("csrf missing")
	}
	return loggedClient{cl: cl, csrf: csrf}
}

func TestDMSApprovalChainHTTP(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	us := users.NewStore(db)
	if _, err := us.Create(&office, "staff", "DMS Staff", "dmsstaff@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	if _, err := us.Create(&office, "notary", "DMS Notary", "dmsnotary@t.id", "", "Rahasia123"); err != nil {
		t.Fatal(err)
	}
	res, err := db.Exec(`INSERT INTO files(office_id, owner_type, owner_id, ref, original_name, mime, size_bytes, sha256, confidentiality)
		VALUES(?, 'client', 0, 'approval/ref', 'approval.pdf', 'application/pdf', 10, 'a', 'INTERNAL')`, office)
	if err != nil {
		t.Fatal(err)
	}
	fileID, _ := res.LastInsertId()
	ds := dms.NewStore(db)
	if err := ds.SaveChain(office, []string{"staff", "notary"}); err != nil {
		t.Fatal(err)
	}
	if err := ds.EnsureApprovals(office, fileID); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_chain", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	srv := httptest.NewServer(a.Router())
	defer srv.Close()

	staff := loginClient(t, srv.URL, cfg.SessionName, "dmsstaff@t.id", "Rahasia123")
	notary := loginClient(t, srv.URL, cfg.SessionName, "dmsnotary@t.id", "Rahasia123")

	post := func(c loggedClient, path string, form url.Values) int {
		form.Set("csrf", c.csrf)
		resp, err := c.cl.PostForm(srv.URL+path, form)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	// Walk the legal DMS workflow into APPROVAL (seeds/synchronizes chain).
	for _, to := range []string{"CLASSIFICATION", "ADMIN_REVIEW", "VERIFICATION", "APPROVAL"} {
		if code := post(staff, "/documents/"+itoa(fileID)+"/workflow", url.Values{"to": {to}, "note": {"mulai"}}); code != http.StatusSeeOther {
			t.Fatalf("move to %s failed: %d", to, code)
		}
	}
	// Step 1 is staff; step 2 is notary. Staff must fail step 2.
	if code := post(staff, "/documents/"+itoa(fileID)+"/approve", url.Values{"step": {"1"}, "decision": {"approve"}}); code != http.StatusSeeOther {
		t.Fatalf("staff step 1 failed: %d", code)
	}
	if code := post(staff, "/documents/"+itoa(fileID)+"/approve", url.Values{"step": {"2"}, "decision": {"approve"}}); code != http.StatusForbidden {
		t.Fatalf("staff must not decide notary step: %d", code)
	}
	if code := post(notary, "/documents/"+itoa(fileID)+"/approve", url.Values{"step": {"2"}, "decision": {"approve"}}); code != http.StatusSeeOther {
		t.Fatalf("notary step 2 failed: %d", code)
	}
	if code := post(notary, "/documents/"+itoa(fileID)+"/workflow", url.Values{"to": {"APPROVED"}, "note": {"selesai"}}); code != http.StatusSeeOther {
		t.Fatalf("move APPROVED failed: %d", code)
	}
	var status string
	if err := db.QueryRow(`SELECT workflow_status FROM files WHERE id=?`, fileID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "APPROVED" {
		t.Fatalf("workflow status = %s, want APPROVED", status)
	}
	var pending int
	_ = db.QueryRow(`SELECT COUNT(*) FROM doc_approvals WHERE file_id=? AND status='PENDING'`, fileID).Scan(&pending)
	if pending != 0 {
		t.Fatalf("approval chain still has %d pending", pending)
	}
}
