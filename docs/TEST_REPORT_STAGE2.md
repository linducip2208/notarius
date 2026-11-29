# TEST REPORT — STAGE 2

## Environment

- Go **1.26.11** (`go.mod`; toolchain auto-download)
- Windows / MySQL 8.4.3 lokal
- Database uji terisolasi: `notaryos_audit_test`
- Chrome + `playwright-core` 1.65.1 untuk smoke browser

## Hasil

| Perintah | Hasil |
|---|---|
| `gofmt -l internal cmd tests` | bersih |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test ./... -count=1` | PASS (unit; integration skip tanpa DSN) |
| `NOTARYOS_TEST_DSN=... go test ./tests -count=1 -v` | **PASS 55/55**, migrasi **39** |
| Concurrency suite `-count=3` | PASS |
| `govulncheck ./...` | **No vulnerabilities found** (Go 1.26.11) |
| `gosec ./...` | 0 HIGH; 114 LOW/MEDIUM ditriase (mayoritas false positive/taint) |
| `go test -race ./internal/...` | **PASS** di WSL Ubuntu (Go 1.26.11 + gcc 13.3) |
| Restore drill lokal (DB + berkas) | PASS — counts dan SHA-256 cocok |
| Browser smoke Playwright | PASS (lihat `E2E_TEST_REPORT.md`) |
| Migration dari DB kosong | 39 diterapkan |
| Migration dari schema versi lama | Diuji incremental: DB 037 → 038/039 diterapkan otomatis |

## Tes baru Stage 2

- `tests/session_security_test.go`: digest-only storage, legacy rotation,
  expiry removal, token digest tidak bisa dipakai sebagai cookie.
- `tests/mfa_http_test.go`: enroll, seed terenkripsi, logout, login challenge,
  TOTP verify.
- `tests/dms_approval_http_test.go`: chain staff→notary, 403 pada step salah,
  APPROVED hanya setelah lengkap.
- `tests/portal_isolation_test.go`: akun portal tidak bisa membaca klien lain.
- `tests/deed_lifecycle_http_test.go`: approve (saksi+nomer+repertorium) →
  sign → archive → PDF lewat handler nyata.
- `tests/concurrency_stage2_test.go`: 100 approval, payment, DMS version,
  assignment, invoice number.
- `tests/multitenant_http_test.go`: IDOR HTTP lintas kantor + search/export.
- `tests/audit_chain_test.go`: chain concurrent, tamper, missing row.
- `tests/worker_test.go`: named lock reminder + 409 saat lock dipegang.
- `internal/middleware/csp_test.go`: nonce injection, non-HTML passthrough.
- `internal/middleware/session_test.go`: cookie rotation.
- `internal/auth/auth_test.go`: revoke-all.
- `internal/app/helpers_test.go`: roleSatisfies, assignment roles, etc.

## Tidak dapat dijalankan / belum terbukti

1. GitHub Actions belum dieksekusi dari host ini; race lokal WSL sudah PASS.
2. Browser E2E penuh semua modul — smoke auth/klien/request/DMS/keuangan sudah,
   MFA/DMS approval chain/portal browser/CMS belum.
3. Restore VPS produksi — drill DB+berkas lokal PASS, VPS belum.
4. OCR nyata — Tesseract tidak ada di host audit.
5. Uji multi-instance nyata — logika lock diuji, dua proses produksi belum
   dijalankan bersamaan.

## Catatan

Error console dari Kaspersky/proxy lokal yang menyuntikkan CSP kedua difilter
pada E2E; header CSP aplikasi sendiri diverifikasi memiliki nonce dan tidak
memakai `script-src 'unsafe-inline'`.
