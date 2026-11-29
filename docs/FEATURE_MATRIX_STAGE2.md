# FEATURE MATRIX — STAGE 2

Legenda: **T** implemented + automated tested, **I** implemented but not full
E2E, **P** partial/config-dependent, **B** blocked external, **L** legal/notary
validation required.

| Kapabilitas | Status | Bukti / catatan |
|---|---|---|
| Login/logout/logout-all | T | auth/middleware + integrasi sesi |
| Ganti password + revoke semua sesi | T | HTTP test |
| Session token hashing | T | digest-only, legacy rotation |
| MFA TOTP | I | unit; E2E MFA tidak dijalankan |
| RBAC server-side | T | unit + HTTP |
| Tenant isolation | T | store + HTTP 404/403 |
| Clients CRUD/search/merge | T | integrasi + browser smoke |
| Request workflow + assignment | T | integrasi, concurrency, browser create |
| Checklist/workflow engine | I | integrasi, bukan semua layar |
| Deed version/approve/numbering | T | 100 concurrent approval |
| Repertorium | T | concurrency proof |
| Deed sign/archive/handover | I | integrasi, bukan PSrE |
| Wills | I | akses terbatas; **L** |
| Legalisasi/waarmerking | I | register; **L** |
| Templates approved | I | UI/store |
| PDF/DOCX export | I | unit/export |
| OCR | P/B | butuh Tesseract; host audit tidak ada |
| AHU/OSS | I | asistensi manual, bukan API resmi |
| Invoice/payment/receipt | T | overpay/concurrency |
| Quotation | T | integrasi |
| Piutang/kas/bank/budget/expense | I | UI + store |
| DMS upload/version/approval | T | integrasi + HTTP auth + concurrency |
| DMS share/retention/hold | I | token/expiry/retensi |
| Portal klien | T | isolasi link + HTTP |
| CMS publik/media | T | sanitasi + unit |
| White-label/branding | I | DB/template |
| Reports/dashboard | I | query nyata, tidak semua E2E |
| Audit chain | T | 25 concurrent + tamper |
| Worker reminder lock | T | 409/303 test |
| Backup/restore | I | runbook; VPS **NOT VERIFIED** |
| PPAT | I | legacy; tidak dikembangkan |
| CSP nonce | T | unit + browser |
| Race detector | T | PASS di WSL Linux; CI remote belum dieksekusi |

## Tidak diklaim

- Bukan PSrE/BSrE.
- Bukan integrasi API AHU/OSS resmi.
- Bukan kepatuhan hukum tanpa review notaris.
- OCR produksi belum terbukti.
- Race detector sudah PASS di WSL Linux; CI remote tetap perlu dijalankan.
