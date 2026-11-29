// Stage-2 concurrency proofs against real MySQL. These tests intentionally
// race critical write paths; they must pass repeatedly, not just once.
package integration

import (
	"fmt"
	"sync"
	"testing"

	"notaryos/internal/deeds"
	"notaryos/internal/dms"
	"notaryos/internal/finance"
	"notaryos/internal/requests"
	"notaryos/internal/users"
)

func TestApproveHundredConcurrentAttempts(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	ds := deeds.NewStore(db)
	did, err := ds.CreateDraft(office, nil, "Akta Konkuren 100", "PT", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE deed_drafts SET status='IN_REVIEW' WHERE id=?`, did); err != nil {
		t.Fatal(err)
	}
	const n = 100
	var wg sync.WaitGroup
	var mu sync.Mutex
	won := 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := ds.Approve(did, fmt.Sprintf("KONK100-%d-%d", did, i), 1); err == nil {
				mu.Lock()
				won++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if won != 1 {
		t.Fatalf("exactly one approval must win, won=%d", won)
	}
	var status string
	var repert, numbers int
	if err := db.QueryRow(`SELECT status FROM deed_drafts WHERE id=?`, did).Scan(&status); err != nil {
		t.Fatal(err)
	}
	_ = db.QueryRow(`SELECT COUNT(*) FROM repertorium WHERE deed_id=?`, did).Scan(&repert)
	_ = db.QueryRow(`SELECT COUNT(*) FROM deed_drafts WHERE id=? AND number LIKE 'KONK100-%'`, did).Scan(&numbers)
	if status != "APPROVED" || repert != 1 || numbers != 1 {
		t.Fatalf("inconsistent approval: status=%s repertorium=%d numbers=%d", status, repert, numbers)
	}
	// Only the winner's number may exist in the whole office.
	var allNumbers int
	_ = db.QueryRow(`SELECT COUNT(*) FROM deed_drafts WHERE office_id=? AND number LIKE 'KONK100-%'`, office).Scan(&allNumbers)
	if allNumbers != 1 {
		t.Fatalf("losing attempts left numbers behind: %d", allNumbers)
	}
}

func TestConcurrentPaymentsNeverOverpay(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	clientID := seedClient(t, office, "Pembayar Konkuren")
	fs := finance.NewStore(db)
	invID, err := fs.CreateInvoice(office, clientID, nil, "INV-KONK", []finance.Line{
		{Description: "Jasa", Qty: 1, UnitPrice: 1000000},
	}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	const attempts = 25
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCount := 0
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := fs.RecordPayment(office, invID, 100000, "CASH", fmt.Sprintf("K-%d", i), nil); err == nil {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if okCount != 10 {
		t.Fatalf("expected exactly 10 accepted 100k payments, got %d", okCount)
	}
	var paid, total, sum string
	var status string
	if err := db.QueryRow(`SELECT paid, total, status FROM invoices WHERE id=?`, invID).Scan(&paid, &total, &status); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM payments WHERE invoice_id=?`, invID).Scan(&sum); err != nil {
		t.Fatal(err)
	}
	if paid != "1000000.00" || total != "1000000.00" || sum != "1000000.00" || status != "PAID" {
		t.Fatalf("overpay/inconsistent: paid=%s total=%s sum=%s status=%s", paid, total, sum, status)
	}
}

func TestConcurrentDMSVersionsUnique(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	res, err := db.Exec(`INSERT INTO files(office_id, owner_type, owner_id, ref, original_name, mime, size_bytes, sha256)
		VALUES(?, 'client', 0, 'concurrent/ref', 'doc.pdf', 'application/pdf', 10, 'seed')`, office)
	if err != nil {
		t.Fatal(err)
	}
	fileID, _ := res.LastInsertId()
	ds := dms.NewStore(db)
	const n = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := ds.AddVersion(office, fileID, fmt.Sprintf("ref-%d", i), fmt.Sprintf("sha-%d", i), int64(i+1), "concurrent", nil); err == nil {
				mu.Lock()
				success++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if success != n {
		t.Fatalf("all serialized versions should succeed, got %d/%d", success, n)
	}
	var rows, distinct int
	_ = db.QueryRow(`SELECT COUNT(*), COUNT(DISTINCT version_no) FROM doc_versions WHERE file_id=?`, fileID).Scan(&rows, &distinct)
	if rows != n || distinct != n {
		t.Fatalf("version integrity broken: rows=%d distinct=%d", rows, distinct)
	}
	var maxNo int
	_ = db.QueryRow(`SELECT MAX(version_no) FROM doc_versions WHERE file_id=?`, fileID).Scan(&maxNo)
	if maxNo != n {
		t.Fatalf("version sequence gap: max=%d want=%d", maxNo, n)
	}
}

func TestConcurrentAssignmentKeepsOneConsistentWinner(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	clientID := seedClient(t, office, "Klien Assign")
	reqID, err := requests.NewStore(db).Create(office, clientID, firstServiceID(t), "Assign Konkuren", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	us := users.NewStore(db)
	var staff []int64
	for i := 0; i < 5; i++ {
		id, err := us.Create(&office, "staff", fmt.Sprintf("Staf %d", i), fmt.Sprintf("assign%d@t.id", i), "", "Rahasia123")
		if err != nil {
			t.Fatal(err)
		}
		staff = append(staff, id)
	}
	rs := requests.NewStore(db)
	const n = 25
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			uid := staff[i%len(staff)]
			if _, err := rs.Assign(office, reqID, &uid, nil); err != nil {
				t.Errorf("assignment %d failed: %v", i, err)
			}
		}(i)
	}
	wg.Wait()
	d, err := rs.Get(office, reqID)
	if err != nil || d.AssigneeID == nil {
		t.Fatalf("assignee missing after concurrent writes: %+v %v", d, err)
	}
	var events int
	_ = db.QueryRow(`SELECT COUNT(*) FROM request_events WHERE request_id=? AND note LIKE 'Penanggung jawab:%'`, reqID).Scan(&events)
	if events != n {
		t.Fatalf("assignment timeline lost events: %d/%d", events, n)
	}
}

func TestConcurrentInvoiceNumberUnique(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	clientID := seedClient(t, office, "Klien Invoice")
	fs := finance.NewStore(db)
	const n = 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := fs.CreateInvoice(office, clientID, nil, "SAME-NUMBER", []finance.Line{
				{Description: "Jasa", Qty: 1, UnitPrice: 1000},
			}, 0, ""); err == nil {
				mu.Lock()
				success++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if success != 1 {
		t.Fatalf("unique invoice number must allow one success, got %d", success)
	}
}

func TestPaymentIdempotencyKeyPreventsDoublePayment(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	clientID := seedClient(t, office, "Idem Client")
	fs := finance.NewStore(db)
	invID, err := fs.CreateInvoice(office, clientID, nil, "INV-IDEM", []finance.Line{
		{Description: "Jasa", Qty: 1, UnitPrice: 500000},
	}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	created, err := fs.RecordPaymentKey(office, invID, 500000, "CASH", "IDEM-1", nil, "idem-key-1")
	if err != nil || !created {
		t.Fatalf("first payment: created=%v err=%v", created, err)
	}
	created, err = fs.RecordPaymentKey(office, invID, 500000, "CASH", "IDEM-1-retry", nil, "idem-key-1")
	if err != nil || created {
		t.Fatalf("retry must be idempotent: created=%v err=%v", created, err)
	}
	var n int
	var paid, status string
	if err := db.QueryRow(`SELECT COUNT(*) FROM payments WHERE invoice_id=?`, invID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT paid, status FROM invoices WHERE id=?`, invID).Scan(&paid, &status); err != nil {
		t.Fatal(err)
	}
	if n != 1 || paid != "500000.00" || status != "PAID" {
		t.Fatalf("double payment: n=%d paid=%s status=%s", n, paid, status)
	}
}

func TestPaymentIdempotencyKeyConcurrent(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	clientID := seedClient(t, office, "Idem Concurrent")
	fs := finance.NewStore(db)
	invID, err := fs.CreateInvoice(office, clientID, nil, "INV-IDEM-CONC", []finance.Line{
		{Description: "Jasa", Qty: 1, UnitPrice: 750000},
	}, 0, "")
	if err != nil {
		t.Fatal(err)
	}
	const n = 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	createdCount := 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			created, err := fs.RecordPaymentKey(office, invID, 750000, "TRANSFER", "IDEM-CONC", nil, "idem-conc-1")
			if err != nil {
				t.Errorf("payment %d: %v", i, err)
				return
			}
			if created {
				mu.Lock()
				createdCount++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if createdCount != 1 {
		t.Fatalf("idempotent concurrent payment created %d rows, want 1", createdCount)
	}
	var payments int
	var paid, status string
	_ = db.QueryRow(`SELECT COUNT(*) FROM payments WHERE invoice_id=?`, invID).Scan(&payments)
	_ = db.QueryRow(`SELECT paid, status FROM invoices WHERE id=?`, invID).Scan(&paid, &status)
	if payments != 1 || paid != "750000.00" || status != "PAID" {
		t.Fatalf("idempotency broken: payments=%d paid=%s status=%s", payments, paid, status)
	}
}
