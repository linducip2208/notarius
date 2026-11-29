// Audit hash-chain reliability against real MySQL.
package integration

import (
	"io"
	"log/slog"
	"sync"
	"testing"

	"notaryos/internal/audit"
)

func TestAuditChainConcurrentAndTamperDetection(t *testing.T) {
	clean(t)
	office := seedOffice(t)
	logger := audit.New(db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	const n = 25
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if err := logger.RecordStrict(audit.Entry{
				Action: "stage2.test", Entity: "test", EntityID: "chain",
				Detail: "event", OfficeID: &office,
			}); err != nil {
				t.Errorf("audit append %d: %v", i, err)
			}
		}(i)
	}
	wg.Wait()
	if err := logger.Verify(0); err != nil {
		t.Fatalf("concurrent chain verification failed: %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action='stage2.test'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != n {
		t.Fatalf("expected %d audit rows, got %d", n, count)
	}

	var victim int64
	if err := db.QueryRow(`SELECT id FROM audit_logs WHERE action='stage2.test' ORDER BY id LIMIT 1 OFFSET 3`).Scan(&victim); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE audit_logs SET detail='tampered' WHERE id=?`, victim); err != nil {
		t.Fatal(err)
	}
	if err := logger.Verify(0); err == nil {
		t.Fatal("tampered audit row must fail verification")
	}
}

func TestAuditChainDetectsMissingRow(t *testing.T) {
	clean(t)
	logger := audit.New(db, slog.New(slog.NewTextHandler(io.Discard, nil)))
	for i := 0; i < 5; i++ {
		logger.Record(audit.Entry{Action: "stage2.missing", Entity: "test", EntityID: "x"})
	}
	var victim int64
	if err := db.QueryRow(`SELECT id FROM audit_logs WHERE action='stage2.missing' ORDER BY id LIMIT 1 OFFSET 2`).Scan(&victim); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM audit_logs WHERE id=?`, victim); err != nil {
		t.Fatal(err)
	}
	if err := logger.Verify(0); err == nil {
		t.Fatal("deleted audit row must break the chain")
	}
}
