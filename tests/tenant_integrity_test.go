// Tenant-integrity and session-revalidation tests against real MySQL.
// These cover the cross-office IDOR class: client/service/request ids are
// global, so every write path must prove the referenced row belongs to the
// caller's office.
package integration

import (
	"testing"
	"time"

	"notaryos/internal/auth"
	"notaryos/internal/clients"
	"notaryos/internal/deeds"
	"notaryos/internal/finance"
	"notaryos/internal/requests"
	"notaryos/internal/users"
)

func firstServiceID(t *testing.T) int64 {
	t.Helper()
	var id int64
	if err := db.QueryRow(`SELECT id FROM services WHERE is_active=1 ORDER BY id LIMIT 1`).Scan(&id); err != nil {
		t.Fatalf("seed service missing: %v", err)
	}
	return id
}

func seedClient(t *testing.T, office int64, name string) int64 {
	t.Helper()
	id, err := clients.NewStore(db).Create(clients.Client{OfficeID: office, Kind: "individual", FullName: name, Phone: "081234567890"})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestRequestRejectsCrossOfficeClient(t *testing.T) {
	clean(t)
	a, b := seedOffice(t), seedOffice(t)
	clientB := seedClient(t, b, "Klien B")
	rs := requests.NewStore(db)
	if _, err := rs.Create(a, clientB, firstServiceID(t), "Salah kantor", "", nil); err == nil {
		t.Fatal("request with another office's client must fail")
	}
	clientA := seedClient(t, a, "Klien A")
	id, err := rs.Create(a, clientA, firstServiceID(t), "Benar", "", nil)
	if err != nil {
		t.Fatalf("same-office request must succeed: %v", err)
	}
	if id == 0 {
		t.Fatal("missing request id")
	}
}

func TestInvoiceRejectsCrossOfficeClientAndRequest(t *testing.T) {
	clean(t)
	a, b := seedOffice(t), seedOffice(t)
	clientA := seedClient(t, a, "Klien A")
	clientB := seedClient(t, b, "Klien B")
	rs, fs := requests.NewStore(db), finance.NewStore(db)
	reqB, err := rs.Create(b, clientB, firstServiceID(t), "Permohonan B", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	lines := []finance.Line{{Description: "Jasa", Qty: 1, UnitPrice: 1000000}}
	if _, err := fs.CreateInvoice(a, clientB, nil, "INV-X1", lines, 0, ""); err == nil {
		t.Fatal("invoice for another office's client must fail")
	}
	if _, err := fs.CreateInvoice(a, clientA, &reqB, "INV-X2", lines, 0, ""); err == nil {
		t.Fatal("invoice linked to another office's request must fail")
	}
	if _, err := fs.CreateInvoice(a, clientA, nil, "INV-OK", lines, 0, ""); err != nil {
		t.Fatalf("same-office invoice must succeed: %v", err)
	}
}

func TestDeedDraftRejectsCrossOfficeRequest(t *testing.T) {
	clean(t)
	a, b := seedOffice(t), seedOffice(t)
	clientB := seedClient(t, b, "Klien B")
	reqB, err := requests.NewStore(db).Create(b, clientB, firstServiceID(t), "Permohonan B", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	ds := deeds.NewStore(db)
	if _, err := ds.CreateDraft(a, &reqB, "Draf salah", "Other", nil, nil); err == nil {
		t.Fatal("deed draft linked to another office's request must fail")
	}

	clientA := seedClient(t, a, "Klien A")
	reqA, err := requests.NewStore(db).Create(a, clientA, firstServiceID(t), "Permohonan A", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ds.CreateDraft(a, &reqA, "Draf benar", "Other", nil, nil); err != nil {
		t.Fatalf("same-office deed draft must succeed: %v", err)
	}
}

func TestAppointmentRejectsCrossOfficeClient(t *testing.T) {
	clean(t)
	a, b := seedOffice(t), seedOffice(t)
	clientB := seedClient(t, b, "Klien B")
	if _, err := requests.NewStore(db).Schedule(a, clientB, nil, time.Now().Add(time.Hour), "Tanda tangan"); err == nil {
		t.Fatal("appointment for another office's client must fail")
	}
	clientA := seedClient(t, a, "Klien A")
	if _, err := requests.NewStore(db).Schedule(a, clientA, nil, time.Now().Add(time.Hour), "Tanda tangan"); err != nil {
		t.Fatalf("same-office appointment must succeed: %v", err)
	}
}

func TestRequestAssignmentIsOfficeScoped(t *testing.T) {
	clean(t)
	a, b := seedOffice(t), seedOffice(t)
	clientA := seedClient(t, a, "Klien A")
	rs := requests.NewStore(db)
	reqA, err := rs.Create(a, clientA, firstServiceID(t), "Permohonan A", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	us := users.NewStore(db)
	staffA, err := us.Create(&a, "staff", "Staf A", "staffa@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	staffB, err := us.Create(&b, "staff", "Staf B", "staffb@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rs.Assign(a, reqA, &staffB, nil); err == nil {
		t.Fatal("assigning another office's staff must fail")
	}
	name, err := rs.Assign(a, reqA, &staffA, nil)
	if err != nil || name != "Staf A" {
		t.Fatalf("same-office assignment failed: %q %v", name, err)
	}
	d, err := rs.Get(a, reqA)
	if err != nil || d.AssigneeName != "Staf A" || d.AssigneeID == nil || *d.AssigneeID != staffA {
		t.Fatalf("assignee not persisted: %+v %v", d, err)
	}
	if _, err := rs.Assign(a, reqA, nil, nil); err != nil {
		t.Fatal(err)
	}
	d, _ = rs.Get(a, reqA)
	if d.AssigneeID != nil || d.AssigneeName != "" {
		t.Fatalf("assignee not cleared: %+v", d)
	}
}

func TestSessionRevalidatesRoleAndActiveFlag(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	us := users.NewStore(db)
	uid, err := us.Create(&office, "office_admin", "Admin", "admin@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	store := auth.NewSQLStore(db, time.Hour)
	sess, err := store.Create(uid, "office_admin")
	if err != nil {
		t.Fatal(err)
	}
	got, ok := store.Get(sess.Token)
	if !ok || got.Role != "office_admin" {
		t.Fatalf("fresh session invalid: %+v %v", got, ok)
	}
	// Role downgrade in the database must take effect without waiting 12h.
	if _, err := db.Exec(`UPDATE users u JOIN roles r ON r.name='staff' SET u.role_id=r.id WHERE u.id=?`, uid); err != nil {
		t.Fatal(err)
	}
	rotated, ok := store.Get(sess.Token)
	if !ok || rotated.Role != "staff" || !rotated.Rotated || rotated.Token == sess.Token {
		t.Fatalf("role change must revalidate and rotate: %+v %v", rotated, ok)
	}
	if _, ok := store.Get(sess.Token); ok {
		t.Fatal("old token must be invalid after privilege-change rotation")
	}
	sess = rotated
	// Deactivation must revoke the rotated session immediately.
	if _, err := db.Exec(`UPDATE users SET is_active=0 WHERE id=?`, uid); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Get(sess.Token); ok {
		t.Fatal("inactive user's session must be rejected")
	}
	var n int
	_ = db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE token=?`, sess.Token).Scan(&n)
	if n != 0 {
		t.Fatal("stale session row should be deleted")
	}
}

func TestClientMergeRelinksEveryClientOwnedTable(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	cs := clients.NewStore(db)
	winner := seedClient(t, office, "Klien Utama")
	loser := seedClient(t, office, "Klien Ganda")
	// A request is needed for matter_parties (FK) and will registration.
	reqID, err := requests.NewStore(db).Create(office, loser, firstServiceID(t), "Permohonan ganda", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := cs.AddRep(loser, clients.Rep{Name: "Perwakilan", Position: "Direktur"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO client_specimens(office_id, client_id, kind, file_id) VALUES(?,?,'TTD',0)`, office, loser); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO matter_parties(office_id, request_id, client_id, role) VALUES(?,?,?,'PIHAK')`, office, reqID, loser); err != nil {
		t.Fatal(err)
	}
	ds := deeds.NewStore(db)
	if _, err := ds.RegisterLegalization(office, "LEGALISASI", "LEG-MERGE", loser, "Dokumen", 100000, nil); err != nil {
		t.Fatal(err)
	}
	ws := deeds.NewWillStore(db)
	if _, err := ws.Register(office, loser, nil, "W-MERGE"); err != nil {
		t.Fatal(err)
	}
	us := users.NewStore(db)
	portalUID, err := us.Create(&office, "client", "Portal Ganda", "portalmerge@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	if err := us.LinkClient(portalUID, loser); err != nil {
		t.Fatal(err)
	}
	mp, err := cs.MergePreview(office, winner, loser)
	if err != nil {
		t.Fatal(err)
	}
	if mp.Legalizations != 1 || mp.Wills != 1 || mp.Reps != 1 || mp.Specimens != 1 || mp.Parties != 1 || mp.Portals != 1 {
		t.Fatalf("preview counts incomplete: %+v", mp)
	}
	if err := cs.MergeClients(office, winner, loser, nil); err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, q := range []struct {
		table string
		sql   string
	}{
		{"legalizations", `SELECT COUNT(*) FROM legalizations WHERE client_id=?`},
		{"wills", `SELECT COUNT(*) FROM wills WHERE client_id=?`},
		{"reps", `SELECT COUNT(*) FROM client_representatives WHERE client_id=?`},
		{"specimens", `SELECT COUNT(*) FROM client_specimens WHERE client_id=?`},
		{"parties", `SELECT COUNT(*) FROM matter_parties WHERE client_id=?`},
		{"portals", `SELECT COUNT(*) FROM user_client_links WHERE client_id=?`},
	} {
		var n int
		if err := db.QueryRow(q.sql, winner).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q.table, err)
		}
		counts[q.table] = n
	}
	for table, n := range counts {
		if n != 1 {
			t.Fatalf("%s not relinked to winner: %d rows", table, n)
		}
	}
	var loserLeft int
	_ = db.QueryRow(`SELECT COUNT(*) FROM legalizations WHERE client_id=?`, loser).Scan(&loserLeft)
	if loserLeft != 0 {
		t.Fatal("loser still owns legalization rows after merge")
	}
}

func TestReplaceClientLinkKeepsSinglePortalIdentity(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	us := users.NewStore(db)
	uid, err := us.Create(&office, "client", "Portal", "portal@t.id", "", "Rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	c1 := seedClient(t, office, "Klien Satu")
	c2 := seedClient(t, office, "Klien Dua")
	if err := us.ReplaceClientLink(uid, c1); err != nil {
		t.Fatal(err)
	}
	if err := us.ReplaceClientLink(uid, c2); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM user_client_links WHERE user_id=?`, uid).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("portal account must have exactly one client link, got %d", n)
	}
	if got := us.LinkedClient(uid); got != c2 {
		t.Fatalf("LinkedClient = %d, want %d", got, c2)
	}
}
