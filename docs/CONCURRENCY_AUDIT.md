# CONCURRENCY & TRANSACTION AUDIT — STAGE 2

## Metode

Semua uji memakai MySQL 8 asli (`notaryos_audit_test`), bukan mock/SQLite.
Data dibersihkan per test. Uji dijalankan berulang (`-count=3` dan `-count=5`).

## Bukti

| Skenario | Tes | Hasil |
|---|---|---|
| 100 approval/numbering bersamaan | `TestApproveHundredConcurrentAttempts` | PASS — tepat 1 menang, 1 nomor, 1 repertorium |
| 25 pembayaran 100k pada invoice 1jt | `TestConcurrentPaymentsNeverOverpay` | PASS — 10 diterima, total 1.000.000, status PAID |
| 20 versi DMS bersamaan | `TestConcurrentDMSVersionsUnique` | PASS — 20 baris, versi 1..20 tanpa gap |
| 25 assignment bersamaan | `TestConcurrentAssignmentKeepsOneConsistentWinner` | PASS — 1 assignee final, 25 event timeline |
| 10 invoice nomor sama | `TestConcurrentInvoiceNumberUnique` | PASS — 1 sukses, unique constraint menahan sisanya |
| 25 audit event bersamaan | `TestAuditChainConcurrentAndTamperDetection` | PASS — 25 baris, chain valid |
| Approval 8 (legacy) | `TestApproveConcurrent` | PASS |

Perulangan: `go test ./tests -count=3 -run 'TestApproveHundred|TestConcurrentPayments|TestConcurrentDMSVersions|TestConcurrentAssignment|TestConcurrentInvoice'` → PASS.

## Mekanisme locking

- **Approval/nomor**: transaksi + `SELECT deed FOR UPDATE` + lock baris kantor +
  unique `uq_deed_number`/`uq_repert`; retry hanya bila duplicate `entry_no`.
- **Versi akta**: `SELECT ... FOR UPDATE` pada deed dalam transaksi.
- **DMS version**: lock baris `files` + `MAX(version_no)` + unique `uq_docver`.
- **Pembayaran**: transaksi + `SELECT invoice FOR UPDATE`; overpay ditolak.
- **Invoice number**: unique `(office_id, number)`.
- **Assignment**: update baris request + event timeline.
- **Audit**: singleton row `audit_chain_lock` (migrasi 039) + `FOR UPDATE`.
- **Worker reminder**: MySQL `GET_LOCK('notaryos_reminders')` pada koneksi
  khusus; instance lain mendapat 0 dan melewati batch.

## Idempotency

- Pembayaran: form membawa idempotency key acak per render; unique
  `payments.idem_key` + transaksi membuat retry menjadi no-op. Diuji
  `TestPaymentIdempotencyKeyPreventsDoublePayment`.
- Approval deed: transisi status + unique number/repertorium mencegah ganda.
- DMS version: unique `(file_id, version_no)`.
- Audit: bukan idempotent (setiap aksi adalah event), tetapi chain konsisten.

## Deadlock / retry

- Retry terbatas hanya pada duplicate entry yang dikenal (deed repertorium,
  DMS version), bukan pada semua error.
- Tidak ada retry untuk auth, pembayaran, atau tenant error.
- Semua transaksi memakai `defer Rollback()`; commit diperiksa pada jalur kritis.

## Kesimpulan

Tidak ditemukan nomor ganda, pembayaran ganda, atau versi duplikat pada uji
konkuren yang dijalankan. Bukti ini terbatas pada beban 100 request dan satu
instance MySQL; uji beban produksi multi-node belum dilakukan.
