# AUDIT REPORT — NOTARYOS

Tanggal audit: 2026-11-29
Ruang lingkup: seluruh repository `D:\project laravel\notaris` (branch `main`,
working tree sudah kotor sebelum audit; perubahan pengguna dipertahankan).

## 1. Repository map (diverifikasi dari kode, bukan README)

| Lapisan | Implementasi aktual |
|---|---|
| Entrypoint | `cmd/notaryos/main.go` |
| HTTP/router | `internal/app/app.go` (chi), 42 paket Go |
| Template | `internal/app/templates/*.gohtml` (Tabler/Metronic-style server-rendered + HTMX) |
| Database | MySQL 8, `migrations/001..039`, runner `internal/database` |
| Auth/session | `internal/auth` (bcrypt cost 12, session MySQL), `internal/mfa` (TOTP) |
| RBAC | `internal/rbac` + cermin DB `role_permissions` |
| Domain | `clients`, `requests`, `deeds`, `finance`, `dms`, `corp`, `gov`, `cms`, `doctpl` |
| Berkas | `internal/storage` (lokal/S3-compatible), `internal/files` (validasi MIME + SHA-256) |
| Audit | `internal/audit` (hash chain HMAC) |
| Worker | `internal/workers`, ticker sesi/pengingat di `app.New` |
| Deploy | `deploy/` (systemd, nginx, backup/restore, Dockerfile) |
| Tes | 128 unit test di `internal/`, 35 integration test MySQL di `tests/` |

Alur bisnis utama yang benar-benar terhubung: klien → permohonan → checklist/
workflow → draf akta berversi → review → pengesahan (nomor + repertorium) →
tanda tangan internal → serah-terima → arsip; invoice → pembayaran → kuitansi;
DMS versi/approval/retensi; portal klien; rekap laporan.

Batas domain: repository memang sudah memuat register PPAT (warisan versi
sebelumnya). Audit ini **tidak menambah** alur PPAT baru, tidak membuat
persyaratan hukum baru, dan tidak mengklaim kepatuhan hukum tanpa review
notaris.

## 2. Skor awal vs akhir

| Kategori | Bobot | Awal | Akhir | Alasan singkat |
|---|---:|---:|---:|---|
| Arsitektur | 15% | 74 | 78 | Modular monolith konsisten; beberapa file handler sangat besar. |
| Backend | 15% | 68 | 73 | Build/vet/test hijau; error DB masih banyak diabaikan. |
| Database | 15% | 78 | 83 | FK/unique/index baik; tenant check aplikasi awalnya bolong (diperbaiki). |
| Keamanan | 15% | 64 | 79 | Ditemukan eskalasi peran + mutasi DMS oleh auditor/finance + SVG XSS; diperbaiki. |
| Workflow bisnis | 15% | 76 | 81 | Alur inti lengkap; penugasan petugas tadinya tidak ada (ditambahkan). |
| Frontend/UI | 10% | 70 | 73 | Fungsional; beberapa form tampil walau server menolak (DMS diperbaiki). |
| Testing | 10% | 58 | 72 | 47 tes integrasi nyata + tes otorisasi HTTP baru; race belum bisa dijalankan. |
| Deploy/dokumentasi | 5% | 68 | 75 | Deploy ada; dokumen lama tidak sinkron (diperbarui). |
| **Total** | 100% | **70,2** | **77,4** | Dibulatkan **77/100**. |

Skor tidak dinaikkan untuk fitur yang hanya punya menu atau belum diuji.

## 3. Temuan utama dan status

Severity: C=Critical, H=High, M=Medium, L=Low.

| # | Sev | Temuan | Bukti | Dampak | Status |
|---|---|---|---|---|---|
| 1 | C | `office_admin` bisa membuat akun `super_admin`/`notary` lewat `POST /users` | `internal/app/ext.go` `userCreate` sebelum perbaikan hanya cek `users.manage` | Eskalasi hak akses lintas kantor | **FIXED** `creatableRoles`, tes HTTP |
| 2 | C | Auditor (read-only) dan finance bisa mengubah metadata/kerahasiaan/versi/workflow dokumen; staff juga bisa menurunkan klasifikasi | `dmsSaveMeta`, `dmsNewVersion`, `dmsMove`, `dmsLink`, `dmsFieldsSave`, `dmsChecklistSet` memakai `requireStaff` | Declassify RESTRICTED + ganti isi dokumen | **FIXED** izin `doc.manage` + `requireDocManage` + clearance per-file, tes HTTP |
| 3 | C | Bulk approve DMS melewati rantai persetujuan | `dmsBulk` action `approve` hanya `requireWrite` | Dokumen bisa APPROVED tanpa approval chain | **FIXED** `PermApproveDeed` + `chainSatisfied` |
| 4 | H | Invoice/permohonan/draf akta/janji bisa merujuk klien/permohonan kantor lain | `requests.Create`, `CreateInvoice`, `CreateDraft`, `Schedule` hanya mengandalkan FK global | Kebocoran & korupsi data lintas tenant | **FIXED** validasi office di store + tes integrasi |
| 5 | H | `userLink` bisa menautkan akun portal kantor lain; akun portal bisa punya banyak link | `internal/app/ext.go` + `users.LinkClient` | Salah isolasi portal | **FIXED** cek office/role + `ReplaceClientLink` |
| 6 | H | Halaman `/roles` menampilkan pengguna semua kantor ke office_admin | query `users` tanpa filter office | Kebocoran daftar staf/email | **FIXED** filter office |
| 7 | H | SVG CMS divalidasi hanya 512 byte pertama, lalu disajikan inline | `cms.ValidateMedia` + `mediaServe` | Stored XSS setelah byte 512 | **FIXED** validasi seluruh dokumen + CSP sandbox |
| 8 | H | Sesi tetap memakai role lama dan tetap hidup setelah user dinonaktifkan | `auth.SQLStore.Get` hanya baca tabel sessions | Eks user tetap punya akses hingga 12 jam | **FIXED** join users/roles + is_active, tes integrasi |
| 9 | M | XFF diambil dari entri paling kiri | `middleware.clientIP` | Rate-limit bypass via header palsu | **FIXED** walk dari kanan, tes |
| 10 | M | Map rate limiter tumbuh tanpa batas | `RateLimiter.hits` | Memory leak pada trafik scanner | **FIXED** sweep periodik, tes |
| 11 | M | Audit log menampilkan event sistem semua kantor | `auditPage` / dashboard / export memakai `actor_id IS NULL` | Kebocoran jejak lintas kantor | **FIXED** scope `office_id`, fallback legacy |
| 12 | M | Enumerasi akun lewat pesan/timing login | `users.Authenticate` | Reconnaissance | **FIXED** pesan generik + bcrypt dummy; lockout per akun ditambahkan |
| 13 | M | Auditor bisa membuat register protokol | `protocolCreate` hanya `protocol.view` | Mutasi oleh peran read-only | **FIXED** cek `ReadOnly` |
| 14 | M | Filename pengguna masuk mentah ke `Content-Disposition` | unduhan DMS/berkas | Header injection/UX rusak | **FIXED** `mime.FormatMediaType` helper |
| 15 | M | `ReplaceClientLink` tidak atomik / tidak mengganti link lama | portal | Isolasi portal ambigu | **FIXED** transaksi delete+insert |
| 16 | L | Setup awal bisa balapan membuat dua super_admin | `setupSubmit` | Dua admin pertama | **FIXED** `GET_LOCK('notaryos_setup')` |
| 17 | L | `SaveVersion` membaca versi di luar transaksi | `deeds.SaveVersion` | Retry/bentrok versi saat konkuren | **FIXED** `FOR UPDATE` di dalam transaksi |
| 18 | M | Race test tidak dapat dijalankan di host ini | `go test -race` → `gcc not found` | Race belum terbukti | **NOT VERIFIED** (butuh GCC/CI Linux) |
| 19 | M | Penetapan petugas permohonan tidak ada (kolom `assignee_id` tidak pernah diisi) | grep `assignee` | Beban kerja tidak terlacak | **IMPLEMENTED** assign + workload |
| 20 | M | Merge klien tidak memindahkan legalisasi/wasiat/perwakilan/spesimen/pihak matter/akun portal | `clients.MergeClients` | Riwayat klien terpecah | **IMPLEMENTED** relink lengkap + preview |
| 21 | M | Rantai persetujuan DMS membandingkan nama peran dengan `rbac.Has`, sehingga langkah tidak pernah cocok | `dmsApproveStep` + `role_required` | Approval chain tidak dapat diselesaikan | **FIXED** `roleSatisfies` + tes unit |

## 4. Temuan yang tidak diperbaiki (jujur)

- CSP masih memakai `'unsafe-inline'` untuk script (kebutuhan template Tabler).
- Token sesi disimpan plaintext di tabel `sessions` (bukan hash). DB compromise =
  session hijack; belum diubah karena akan memaksa logout semua sesi.
- Belum ada penetrasi eksternal, uji screen-reader fisik, atau uji restore di VPS
  produksi.
- `go test -race` belum dijalankan (GCC tidak tersedia di host Windows ini).
- Validasi hukum alur akta/wasiat/retensi tetap **wajib review notaris**.
- OCR nyata bergantung pada binary Tesseract yang tidak tersedia di host audit;
  fallback jujur tetap aktif.

## 5. Verifikasi

Lihat `docs/TEST_REPORT.md` dan `docs/DEEPSEEK_BENCHMARK.md` untuk perintah,
keluaran, dan bukti file.
