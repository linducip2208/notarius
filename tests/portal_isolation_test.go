// Portal-client isolation at HTTP level: a linked client must only see its own
// client/request/deed/invoice records, even inside the same office.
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
	"notaryos/internal/requests"
	"notaryos/internal/users"
)

func TestPortalClientCannotReadAnotherClient(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	clientA := seedClient(t, office, "Portal A")
	clientB := seedClient(t, office, "Portal B Rahasia")
	rs := requests.NewStore(db)
	reqA, err := rs.Create(office, clientA, firstServiceID(t), "Permohonan A", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	reqB, err := rs.Create(office, clientB, firstServiceID(t), "Permohonan B Rahasia", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	us := users.NewStore(db)
	uidA, err := us.Create(&office, "client", "Akun Portal A", "portala@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	if err := us.ReplaceClientLink(uidA, clientA); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{SessionName: "t_sess_portal", StorageDir: t.TempDir()}
	a, err := app.New(cfg, db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	srv := httptest.NewServer(a.Router())
	defer srv.Close()
	jar, _ := cookiejar.New(nil)
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := cl.PostForm(srv.URL+"/login", url.Values{"email": {"portala@t.id"}, "password": {"Rahasia123"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("portal login failed: %d", resp.StatusCode)
	}
	bodyOf := func(path string, want int) string {
		resp, err := cl.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("GET %s = %d, want %d", path, resp.StatusCode, want)
		}
		b, _ := io.ReadAll(resp.Body)
		return string(b)
	}
	body := bodyOf("/portal", http.StatusOK)
	if !strings.Contains(body, "Permohonan A") || strings.Contains(body, "Permohonan B Rahasia") {
		t.Fatal("portal list leaked or missed client records")
	}
	bodyOf("/clients/"+itoa(clientB), http.StatusForbidden)
	bodyOf("/requests/"+itoa(reqB), http.StatusForbidden)
	bodyOf("/portal/invoices", http.StatusOK)
	bodyOf("/requests/"+itoa(reqA), http.StatusOK)
}
