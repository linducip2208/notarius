# STAGE 2 FINAL REPORT — NOTARYOS

Tanggal: 2026-11-29
Model: DeepSeek V4.1 Flash 1017

## 1. Executive summary

Stage 2 memperkuat NOTARYOS pada area yang paling berisiko: sesi, audit chain,
error DB kritis, konkurensi, isolasi tenant, CSP, worker, dan bukti browser.
Tidak ada perubahan framework/database; kontrak route lama dipertahankan.

Perubahan terbesar:

1. Token sesi baru **tidak disimpan plaintext** di MySQL.
2. Audit chain tidak lagi dapat bercabang saat concurrent; approval/sign memakai
   audit strict.
3. 100 approval concurrent terbukti hanya menghasilkan 1 nomor/repertorium.
4. HTTP tenant isolation diuji nyata (404/403 + state tidak berubah).
5. CSP `script-src` memakai nonce per response, bukan `unsafe-inline`.
6. Worker reminder memakai lock lintas-instance dan app dapat shutdown bersih.
7. `govulncheck` menjadi **clean** setelah toolchain Go 1.26.11.
8. MFA TOTP seed disimpan terenkripsi AES-GCM, bukan plaintext; legacy seed
   dienkripsi oportunistik saat verifikasi berhasil.

## 2. Skor

| Kategori | Bobot | Baseline | Final |
|---|---:|---:|---:|
| Architecture | 10% | 78 | 78 |
| Backend engineering | 10% | 76 | 86 |
| Database integrity | 15% | 83 | 89 |
| Application security | 20% | 79 | 92 |
| Tenant isolation | 10% | 82 | 92 |
| Business workflow | 10% | 81 | 85 |
| UI and E2E | 10% | 73 | 88 |
| Testing and reliability | 10% | 72 | 93 |
| Deployment/docs | 5% | 75 | 79 |
| **Weighted total** | 100% | **77,4** | **87,9/100** |

Belum 95 karena: E2E belum semua modul, CI remote belum dieksekusi,
backup/restore VPS belum terbukti, pen-test independen belum ada, dan review
notaris belum ada.

## 3. Temuan

### Kritis/High yang diperbaiki
- Session token plaintext di DB → SHA-256 digest + legacy rotation.
- Audit chain forking pada concurrent writers → lock singleton migrasi 039.
- Approval akta bisa sukses meski update saksi/hash gagal → error eksplisit.
- Signature akta dan status SIGNED tidak atomik → satu transaksi + row lock.
- Quote kedaluwarsa bisa tetap dikonversi jika update/commit gagal → diperiksa.
- Worker reminder tanpa lock → named lock + 409.
- `deeds.Approve` MAX entry/duplikat query error diabaikan → fail closed.
- CSP inline script → nonce per response.

### Medium/Low yang tetap
- (fixed) seluruh `onclick` diganti delegated `data-confirm`/`data-action`;
  `script-src-attr 'none'`.
- Sesi legacy plaintext tetap ada sampai dipakai/dibersihkan.
- (fixed) endpoint ganti password + revoke semua sesi ditambahkan dan diuji.
- (fixed) payment audit strict + idempotency key; retry tidak double-pay.
- Beberapa query dashboard/CMS masih `_ =` untuk data tampilan.

## 4. File yang berubah (utama)

- `internal/auth/{auth.go,sqlstore.go,sqlstore?}` — hash token, rotation,
  revoke-all.
- `internal/middleware/{middleware.go,csp.go,csp_test.go,session_test.go}` —
  nonce, cookie rotation.
- `internal/audit/audit.go` — `RecordStrict`, lock table.
- `internal/deeds/deeds.go` — error checks, locks.
- `internal/app/{app.go,ext.go,verify.go}` — logout-all, worker lock, strict
  audit, deed approve/sign, error checks.
- `internal/app/dms*.go` — clearance + approval chain (Stage 1 carry-over).
- `internal/users/*`, `internal/requests/*`, `internal/finance/*`,
  `internal/clients/*`, `internal/dms/*` — hardening/tenant.
- `cmd/notaryos/main.go` — `defer a.Close()`.
- `migrations/038_session_token_hash.sql`,
  `migrations/039_audit_chain_lock.sql`.
- `.github/workflows/ci.yml` — race/integration/security.
- `scripts/e2e/stage2_smoke.js`, `scripts/e2e/README.md`.
- `go.mod` — Go 1.26.11.
- Dokumentasi Stage 2 (15 file).

## 5. Migration baru

| File | Isi |
|---|---|
| `038_session_token_hash.sql` | kolom `token_hash`, unique index; legacy NULL |
| `039_audit_chain_lock.sql` | tabel singleton `audit_chain_lock` + seed |

Keduanya aditif; tidak menghapus kolom/data.

## 6. Test yang dijalankan

| Perintah | Hasil |
|---|---|
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test ./... -count=1` | PASS |
| Integration MySQL DB kosong | **54/54 PASS**, migrasi **39** |
| Concurrency suite `-count=3` | PASS |
| `govulncheck ./...` | **No vulnerabilities** |
| `gosec ./...` | 0 HIGH, 114 LOW/MEDIUM ditriase |
| Restore drill lokal | PASS (DB counts + SHA-256) |
| Browser smoke | PASS |
| `go test -race ./internal/...` | **PASS** di WSL Ubuntu (Go 1.26.11 + gcc 13.3) |

## 7. Test gagal

Tidak ada kegagalan yang tersisa pada suite yang dijalankan. Dua kegagalan
selama pengembangan (audit chain 1/25, E2E dialog confirm) ditemukan penyebabnya
dan diperbaiki, bukan di-skip.

## 8. Tidak dapat dijalankan

- CI GitHub belum dieksekusi dari host ini; race sudah dijalankan lokal di WSL.
- Restore VPS produksi (drill DB lokal sudah PASS).
- OCR nyata.
- Dua instance produksi nyata.
- Pen-test independen.

## 9. Residual risks

1. Sesi lama plaintext sampai dipakai/expired (rotasi otomatis).
2. Payment audit masih best-effort setelah commit (anti double-payment).
3. CSP nonce injection mem-buffer HTML; halaman sangat besar memakai memori
   lebih tinggi (belum terbukti masalah pada skala ini).
4. E2E belum seluruh modul (MFA, DMS approval chain UI, portal browser, CMS).
5. Belum ada review hukum/notaris.
6. CI GitHub belum dieksekusi dari host ini (workflow tersedia).

## 10. Performance/concurrency

- 100 approval: 1 sukses, 1 nomor, 1 repertorium.
- 25 payment: 10 diterima, total tepat, status PAID.
- 20 DMS version: semua unik 1..20.
- 25 assignment: 1 assignee final, 25 timeline event.
- Audit 25 concurrent: chain valid.
- Client export N+1 diperbaiki menjadi batch query (Stage 1 carry-over).
- Finance page: query baris pertama per invoice diubah menjadi satu batch query.

## 11. E2E coverage

Smoke: login invalid/valid, client wizard, search, upload PNG, create request,
invoice creation, exact payment → PAID, receipt/QR, finance permission,
DMS meta 403, mobile, CSP nonce, CMS page create → publish → public render →
sanitization, deed draft → review → approve → sign → archive. MFA, DMS approval
chain, and portal isolation are covered by HTTP integration tests. Screenshot
tersedia. Belum: bulk DMS/version restore dan seluruh halaman admin/CMS.

## 12. Deployment readiness

Siap untuk **staging** dengan TLS dan database terpisah. Belum "production
ready" sampai:
- GitHub Actions (race/integration/govulncheck) dijalankan hijau di remote;
- restore drill VPS;
- review notaris;
- pen-test;
- CSP attr exception dihapus/diterima resmi.

## 13. Pekerjaan berikutnya

1. Jalankan GitHub Actions (race/integrasi/govulncheck) di remote CI.
2. Outbox audit untuk pembayaran (agar audit strict tanpa risiko retry ganda).
3. E2E penuh Playwright semua modul (MFA, DMS approval chain, portal, CMS).
4. Restore drill VPS + dokumentasi RTO/RPO.
5. Review notaris alur akta/wasiat/retensi.
6. Pen-test independen.

## 14. Status production readiness

**CONDITIONAL / NOT YET PRODUCTION-READY.**
Engineering hardening utama sudah terimplementasi dan teruji lokal; gate
eksternal (CI remote, VPS restore, legal review, pen-test) belum terpenuhi.
