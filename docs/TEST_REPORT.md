# TEST REPORT — NOTARYOS (2026-11-29)

> Stage 2 memperbarui hasil: `go test -race` PASS di WSL Linux dan integration
> menjadi 49 test. Lihat `docs/TEST_REPORT_STAGE2.md`.

## Environment

- Windows, Go 1.26.11 (windows/amd64)
- MySQL 8.4.3 lokal
- Database uji terisolasi: `notaryos_audit_test` (dibuat ulang dari nol)
- Tidak ada kredensial yang dicetak ke log

## Perintah dan hasil

| Perintah | Hasil |
|---|---|
| `gofmt -w <file yang diubah>` | bersih |
| `go build ./...` | **PASS** |
| `go vet ./...` | **PASS** |
| `go test ./...` | **PASS** (unit; paket integrasi skip tanpa DSN) |
| `NOTARYOS_TEST_DSN=... go test ./tests -count=1 -v` | **PASS**, **47 tes**, 20-40 dtk |
| Migrasi pada DB kosong | `test db migrations applied: 39` |
| `go test -race ./internal/...` | **TIDAK DAPAT DIJALANKAN**: `gcc` tidak ada (`cgo: C compiler "gcc" not found`) |

## Bukti integrasi (ringkas)

```
test db migrations applied: 39
--- PASS: TestCMSPerf
--- PASS: TestDMSUploadValidPDF
--- PASS: TestDMSUnauthorizedDownload
--- PASS: TestFinancePaymentOfficeIsolation
--- PASS: TestApproveConcurrent
--- PASS: TestDMSMetaMutationRequiresDocManage
--- PASS: TestUserCreateRejectsPrivilegeEscalation
--- PASS: TestRequestRejectsCrossOfficeClient
--- PASS: TestInvoiceRejectsCrossOfficeClientAndRequest
--- PASS: TestDeedDraftRejectsCrossOfficeRequest
--- PASS: TestAppointmentRejectsCrossOfficeClient
--- PASS: TestRequestAssignmentIsOfficeScoped
--- PASS: TestSessionRevalidatesRoleAndActiveFlag
--- PASS: TestClientMergeRelinksEveryClientOwnedTable
--- PASS: TestReplaceClientLinkKeepsSinglePortalIdentity
...
PASS
ok notaryos/tests 22.525s
```

## Tes baru pada audit ini

- `internal/cms/cms_test.go`:
  - `TestValidateSVGFullDocument` — payload `<script>` setelah byte 512,
    `xlink:href=javascript:`, `href=https`, `foreignObject`, `@import`.
- `internal/rbac/rbac_test.go`:
  - `TestDocManageIsNotGrantedToReadOnlyOrFinance`.
- `internal/middleware/ratelimit_test.go`:
  - `TestClientIPIgnoresForgedLeftmostXFF`.
  - `TestRateLimiterSweepsStaleIPs`.
- `internal/app/helpers_test.go`:
  - `TestCreatableRolesPreventsPrivilegeEscalation`.
  - `TestAttachmentDispositionQuotesUserFilename`.
  - `TestLocalRedirectRejectsExternal`.
- `tests/tenant_integrity_test.go`:
  - cross-office request, invoice, deed draft, appointment;
  - assignment office-scoped + clear;
  - session role/deactivation revalidation;
  - merge relink semua tabel klien;
  - satu tautan portal per akun.
- `tests/http_auth_test.go`:
  - finance & auditor ditolak `POST /documents/{id}/meta`, staff diterima;
  - staff tidak dapat menurunkan klasifikasi RESTRICTED;
  - office_admin ditolak membuat super_admin/notary, boleh membuat staff;
  - ekspor PDF wasiat hanya untuk notary.

## Yang belum diuji

- `go test -race` (butuh GCC/CI Linux).
- Browser E2E penuh setelah perubahan UI (template lolos parse; tes HTTP
  terarah untuk otorisasi).
- Restore backup di VPS produksi.
- OCR nyata (Tesseract tidak tersedia).
- Penetrasi eksternal / SAST / DAST.

## Kesimpulan

Tidak ada tes yang dinonaktifkan atau dilewati untuk mendapatkan hasil hijau.
Pengecualian yang tersisa dicatat eksplisit di atas dan di
`docs/AUDIT_REPORT.md`.
