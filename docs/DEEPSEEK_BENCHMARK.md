# DEEPSEEK BENCHMARK — NOTARYOS

Model: DeepSeek V4.1 Flash 1017
Tanggal: 2026-11-29
Repository: `D:\project laravel\notaris` (branch `main`, working tree sudah dirty
sebelum audit; perubahan pengguna tidak di-reset/stash/overwrite).

> Laporan ini hanya memuat klaim yang didukung kode dan eksekusi. Fitur yang
> tidak diuji ditandai **NOT VERIFIED**.
>
> **Stage 2 (2026-11-29):** laporan lanjutan ada di
> `docs/STAGE2_FINAL_REPORT.md` (skor akhir 85/100, 47 integration test,
> migrasi 039). Angka di bawah adalah baseline Stage 1 dan dipertahankan
> sebagai sejarah.

## A. REPOSITORY UNDERSTANDING

- **Arsitektur**: modular monolith Go + chi, 42 paket. Entry `cmd/notaryos/main.go`;
  komposisi `internal/app`; akses data per domain (`clients`, `requests`,
  `deeds`, `finance`, `dms`, `cms`, ...).
- **Database**: MySQL 8, 39 migrasi, runner idempoten, FK/unique/index.
- **Frontend**: template Go `internal/app/templates/*.gohtml`, Tabler-style,
  HTMX/JS minimal. Tidak ada build SPA.
- **Auth**: bcrypt-12, sesi MySQL, CSRF double-submit, MFA TOTP, RBAC 9 peran,
  rate limit, audit hash chain.
- **Domain**: klien → permohonan/matter → checklist/workflow → akta berversi →
  approve/nomor/repertorium → TTE internal → serah-terima → arsip; invoice/
  pembayaran; DMS versi/approval/retensi; portal; CMS publik.
- **Batas**: PPAT sudah ada sebagai warisan; audit ini tidak menambah alur PPAT.
  Tidak ada klaim kepatuhan hukum tanpa review notaris.

## B. ORIGINAL AUDIT

Skor awal (sebelum perubahan): Arsitektur 74, Backend 68, Database 78,
Keamanan 64, Workflow 76, UI 70, Testing 58, Deployment 68 → **70/100**.

Temuan kritis/tinggi utama:
1. office_admin bisa membuat super_admin/notary (eskalasi).
2. Auditor/finance bisa mengubah metadata/kerahasiaan/versi/workflow DMS.
3. Bulk approve DMS melewati approval chain.
4. Invoice/permohonan/draf/janji dapat merujuk entitas kantor lain.
5. `userLink` lintas kantor + multi-link portal.
6. `/roles` membocorkan pengguna lintas kantor.
7. SVG CMS: validasi 512 byte pertama, disajikan inline.
8. Sesi tidak mengikuti role baru/deaktivasi.
9. XFF spoofing + memory leak rate limiter.
10. Audit log menampilkan event sistem lintas kantor.

Detail: `docs/AUDIT_REPORT.md`.

## C. IMPLEMENTATION

### Keamanan / backend
- `internal/rbac/rbac.go`: permission `doc.manage`; grant ke super_admin,
  office_admin, notary, substitute, staff, doc_operator.
- `internal/app/dms_enterprise.go`: `roleSatisfies` memperbaiki langkah
  persetujuan berbasis nama peran (sebelumnya dibandingkan sebagai permission).
- `internal/app/dms.go`, `dms_enterprise.go`: `requireDocManage` pada
  `dmsSaveMeta`, `dmsNewVersion`, `dmsMove`, `dmsLink`, `dmsRestoreVersion`,
  `dmsFieldsSave`, `dmsChecklistSet`, `fileOCR`; `dmsBulk` approve butuh
  `deed.approve` + `chainSatisfied`; `dmsApproveStep` menolak read-only.
- `internal/app/ext.go`: `creatableRoles`, `userLink` scope + role check,
  `/roles` scope kantor, `protocolCreate` menolak read-only, `taskCreate`
  memvalidasi referensi kantor, assignment handler.
- `internal/auth/sqlstore.go`: `Get` join `users`/`roles` + `is_active`.
- `internal/users`: `ReplaceClientLink`, pesan login generik.
- `internal/auth/auth.go`: bcrypt dummy anti-enumerasi.
- `internal/app/app.go`: lockout per akun, audit scope, setup lock, cleanup
  login_attempts, workload/assignment.
- `internal/middleware/ratelimit.go`: XFF right-to-left + sweep memori.
- `internal/cms/media.go` + `cms.go`: `ValidateSVG` penuh, CSP sandbox.
- `internal/app/http_util.go`: `attachmentDisposition`, `localRedirect`.
- `internal/deeds/deeds.go`: row lock pada `SaveVersion`; validasi request
  office pada `CreateDraft`.
- `internal/requests/requests.go` + `detail.go`: validasi tenant, `Assign`,
  `AssigneeName`, jam kerja.
- `internal/finance/finance.go`: validasi tenant invoice.
- `internal/clients/crm.go`: merge lengkap + preview count.
- `internal/app/setup.go`: `GET_LOCK('notaryos_setup')`.

### Database
- **Baru**: `migrations/036_doc_manage_permission.sql`,
  `migrations/037_request_assignee_index.sql`,
  `migrations/038_session_token_hash.sql`,
  `migrations/039_audit_chain_lock.sql`.
- Tidak ada kolom/tabel baru untuk assignment (memakai `assignee_id` yang sudah ada).
- `Makefile` target manual migrate disinkronkan ke 039.

### API/UI
- Route baru `POST /requests/{id}/assign`.
- Request detail: penanggung jawab + form penetapan; daftar: kolom petugas,
  filter “Tugas Saya”, kartu beban kerja.
- Merge preview menampilkan legalisasi, wasiat, perwakilan, spesimen, pihak
  matter, akun portal.
- DMS detail menyembunyikan form mutasi bagi peran tanpa `doc.manage`.

## D. TEST RESULTS

Perintah yang dijalankan (lihat `docs/TEST_REPORT.md`):

| Perintah | Hasil |
|---|---|
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test ./...` | PASS |
| `NOTARYOS_TEST_DSN=... go test ./tests -count=1 -v` | PASS, 47 tes |
| Migrasi DB kosong | `test db migrations applied: 39` |
| `go test -race ./internal/...` | GAGAL DIJALANKAN — `gcc` tidak ada |

Tes integrasi mencakup: CMS perf, DMS upload/versi/workflow/retensi, isolasi
pembayaran, auth, klien, workflow, akta, overpay, gov, wasiat, reminder,
approve concurrent, CMS lifecycle, quotation, **cross-office**, **assignment**,
**session revalidation**, **merge relink**, **portal link**, dan **HTTP auth**.
Tidak ada tes yang dimatikan untuk memperoleh hasil hijau.

## E. FINAL SCORES

| Kategori | Bobot | Skor |
|---|---:|---:|
| Arsitektur | 15% | 78 |
| Backend | 15% | 73 |
| Database | 15% | 83 |
| Keamanan | 15% | 79 |
| Workflow bisnis | 15% | 81 |
| UI/UX | 10% | 73 |
| Testing | 10% | 72 |
| Deployment/dokumentasi | 5% | 75 |
| **Weighted total** | 100% | **77,4 ≈ 77/100** |

Alasan skor tidak lebih tinggi: file handler besar, error DB masih banyak
diabaikan, CSP `unsafe-inline`, token sesi plaintext, race test belum jalan,
belum ada pen-test/validasi notaris.

## F. EVIDENCE

- Build/test: lihat `docs/TEST_REPORT.md`.
- Migrasi: `tests/integration_test.go` `TestMain` menjalankan
  `database.Migrate(os.DirFS("../migrations"))`; output `applied: 39`.
- Tes otorisasi HTTP: `tests/http_auth_test.go`.
- Tes tenant: `tests/tenant_integrity_test.go`.
- Kode kunci:
  - `internal/rbac/rbac.go:24` (`PermManageDocs`)
  - `internal/app/dms.go` (`requireDocManage`)
  - `internal/app/ext.go` (`creatableRoles`, `requestAssign`)
  - `internal/auth/sqlstore.go` (`Get` join)
  - `internal/cms/media.go` (`ValidateSVG`)
  - `internal/middleware/ratelimit.go` (`clientIP` right-to-left)

## G. REMAINING WORK

- **Tidak terverifikasi**: `go test -race`, pen-test eksternal, uji browser
  penuh setelah perubahan, restore VPS, OCR produksi.
- **Risiko residual**: CSP `unsafe-inline`, token sesi plaintext, login CSRF
  teoritis, push endpoint tanpa sender.
- **Domain/legal**: review notaris atas alur akta, wasiat, retensi, legalisasi.
- **Teknis**: pecah `app.go`/`ext.go`; tambah job lock bila multi-instance;
  pertimbangkan hash token sesi.
- **Deployment**: TLS + `COOKIE_SECURE=true` + `TRUSTED_PROXIES` wajib.

## H. DEEPSEEK PERFORMANCE (self-review)

| Aspek | Nilai | Catatan |
|---|---:|---|
| Pemahaman repository | 8/10 | Memetakan 42 paket, route, store, migrasi; beberapa bagian CMS/PPAT tidak dibedah penuh. |
| Penalaran | 8/10 | Menemukan eskalasi peran, mutasi DMS, tenant IDOR, SVG, sesi. |
| Kualitas implementasi | 8/10 | Perbaikan terfokus, kompatibel, tes; belum refactor besar. |
| Konsistensi multi-file | 8/10 | Store + handler + template + migrasi + tes selaras. |
| Debugging | 8/10 | Memperbaiki template func, DMS guard, test Gagal; tidak ada kegagalan tersisa. |
| Penggunaan tool | 8/10 | Baca/grep/build/test/MySQL lokal; tidak ada akses produksi. |
| Disiplin tes | 7/10 | 35 integrasi + unit; race tidak bisa dijalankan. |
| Kepatuhan instruksi | 8/10 | Tidak reset/stash, tidak push, tidak hapus data, temuan jujur. |
| **Rata-rata** | **7,9/10** | Bukan 10/10 karena residual risk dan cakupan yang belum diuji. |

## Catatan proses

- Working tree sudah berisi perubahan pengguna sebelum audit. Tidak ada
  `git reset --hard`, `git clean -fd`, stash, checkout paksa, atau push.
- Database uji `notaryos_audit_test` terisolasi; database aplikasi tidak
  disentuh. Tidak ada kredensial yang dicetak.
- Dokumen ini tidak mengklaim fitur yang tidak ada di kode.
