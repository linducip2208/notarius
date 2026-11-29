# CHANGELOG
## [0.6.1-stage2] — 2026-11-29 — Session hashing, concurrency proof, CSP nonce
- Session bearer token tidak lagi disimpan plaintext; migrasi 038 + rotasi legacy.
- Logout semua perangkat (`POST /logout/all`); rotasi token saat role berubah.
- Audit chain diserialisasi dengan `audit_chain_lock` (migrasi 039); `RecordStrict`
  untuk approval/sign/repertorium.
- 100 approval concurrent, payment, DMS version, assignment, invoice number tests.
- HTTP tenant-isolation test (office A vs B), worker reminder named lock.
- CSP `script-src` memakai nonce per response; seluruh 47 `onclick` diganti
  `data-confirm`/`data-action`; `script-src-attr 'none'`.
- Ganti password + revoke semua sesi; logout-all; MFA seed AES-GCM; race detector PASS di WSL.
- Browser smoke Playwright/Chrome (auth, klien, request, upload, DMS 403,
  invoice/payment/kuitansi, CMS publish/sanitize, mobile) + screenshot.
- go.mod ke Go 1.26.11; `govulncheck` clean; gosec 0 HIGH; staticcheck clean.
- Restore drill DB + berkas lokal PASS; encrypted GPG backup/restore drill PASS.
- CI diperluas: gofmt, build, vet, unit, race, integration MySQL, govulncheck.
- Dokumentasi Stage 2 lengkap di `docs/STAGE2_*`, `docs/*_AUDIT.md`, dll.

## [0.6.0-audit] — 2026-11-29 — Hardening tenant + DMS + penugasan petugas
- Keamanan: eskalasi peran `POST /users` ditutup (office_admin tidak dapat
  membuat super_admin/notary); `userLink` hanya untuk akun client kantor yang
  sama dan kini mengganti link (atomik); `/roles` scope kantor.
- DMS: permission baru `doc.manage` (Migrasi 036–037). Metadata/kerahasiaan,
  versi, workflow, relasi, field, restore, checklist, dan OCR tidak lagi bisa
  diubah auditor/finance. Bulk approve wajib `deed.approve` + rantai lengkap.
- Tenant integrity: permohonan, invoice, draf akta, dan janji memverifikasi
  `office_id` klien/permohonan di store, bukan hanya FK.
- Sesi: role dan status aktif dibaca ulang tiap request; user nonaktif langsung
  kehilangan sesi.
- Login: pesan generik, bcrypt dummy anti-enumerasi, lockout per akun 20/15
  menit selain 5/15 per email+IP.
- Upload CMS: SVG divalidasi seluruh dokumen (bukan 512 byte) + CSP sandbox.
- Rate limiter: XFF diambil dari hop tak-terpercaya paling kanan + sweep memori.
- Audit: `/audit`, dashboard, export dibatasi `office_id`.
- Fitur: penugasan petugas permohonan + filter "Tugas Saya" + ringkasan beban
  kerja; merge klien memindahkan legalisasi, wasiat, perwakilan, spesimen,
  pihak matter, dan tautan portal.
- Test: 35 tes integrasi MySQL PASS pada DB kosong (migrasi 001?037), tes
  otorisasi HTTP baru. `go test -race` belum dapat dijalankan (GCC tidak ada).
- Dokumentasi: `docs/AUDIT_REPORT.md`, `ARCHITECTURE.md`, `DATABASE.md`,
  `SECURITY_AUDIT.md`, `FEATURE_MATRIX.md`, `API_DOCUMENTATION.md`,
  `TEST_REPORT.md`, `DEPLOYMENT.md`, `DEEPSEEK_BENCHMARK.md`.

## [0.5.18] — 2026-11-24 — Foto profil pengguna
- Migrasi 035: `users.avatar_ref` (nullable, tanpa FK keras; runner toleran 1060).
- Fitur: `POST /settings/avatar` (guard PermViewClient; JPG/PNG/GIF/WebP ≤10MB; auto-crop persegi tengah + re-encode strip metadata via `cms`; simpan via files store ownerType=user; audit `user.avatar`) + `GET /avatar` (milik sendiri, office-scoped, privat).
- UI: foto tampil di topbar + kartu Foto Profil di /settings (fallback inisial bila kosong); form `multipart` + catatan auto-crop.
- Test: `TestSquareCropPNG` hijau (6x6 dari 10x6 + fail-open input rusak).
- Makefile/DEPLOYMENT_GUIDE(c2)/README disinkron ke 035.
- Go-Live: seperti v0.5.17 + unggah foto di /settings, verifikasi tampil di topbar + crop persegi, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.17] — 2026-11-24 — Drill restore diperbaiki + .gitattributes
- BUG NYATA drill B-09: `restore.sh` membuat DB `notaryos_restore` dengan kredensial app, tapi `init.sql` hanya grant `notaryos.*` → restore pasti gagal. `init.sql` kini buat + grant kedua DB; `restore.sh` toleran bila DB sudah ada (`|| true`).
- `.gitattributes`: paksa LF untuk sh/Makefile/sql/go/gohtml/js/css/json/md/yml agar checkout Windows tak merusak kelanjutan baris bash.
- Go-Live: seperti v0.5.16 + jalankan drill restore ke `notaryos_restore` lalu verifikasi counts. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.16] — 2026-11-24 — Mode ringkas sidebar + putusan P1
- Sidebar: tombol "⫷ Ringkas" + tombol ☰ floating; preferensi localStorage. P2 tertutup.
- Putusan P1 terdokumentasi: label nilai grafik + modul Waarmeking/Masuk-Keluar/Estimasi/Laporan-khusus dinyatakan CUKUP dengan modul kini.
- Go-Live: seperti v0.5.15 + verifikasi ringkas/buka sidebar bertahan antar-halaman. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.15] — 2026-11-24 — Ingat tab + UPDATE atomik office-scope
- UX: `ui.js` mengingat tab aktif per halaman (sessionStorage + restore saat load; berlaku semua halaman bertab incl. client_detail) — P1 backlog tertutup.
- Hardening LOW: predikat `AND office_id=?` pada tulis sensitif — dmsSaveMeta, dmsVerify, karantina hash fileDownload, deed review (IN_REVIEW), deedApprove (saksi + request_id + content_hash), bankMatch. Perilaku sama bila check lolos (fail-closed atomik).
- Go-Live: seperti v0.5.14 + verifikasi tab bertahan setelah submit + uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.14] — 2026-11-24 — Badge tugas sidebar (P1 backlog)
- `render()`: `PendingTasks` = COUNT tugas OPEN per kantor (1 query, fail-open 0); badge kuning di menu Tugas sidebar; halaman /tasks tetap guard `PermViewClient`. Backlog P1 tertutup di `UI_UX_BACKLOG.md`.
- Go-Live: seperti v0.5.13 + verifikasi badge Tugas muncul (= tugas OPEN) dan hilang saat 0. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.13] — 2026-11-24 — Kunci guard tugas + auto-scan ClamAV + sinkron audit
- Guard: `taskCreate`/`taskDone` beralih ke `requireWrite` (auditor tertutup; GET /tasks tetap 200 sesuai matriks izin — yang dikunci hanya POST tulis).
- Upload: auto-scan ClamAV best-effort di `fileUpload` bila `CLAMAV_ADDR` diset (timeout 5 dtk, cap 64MB, fail-open; TERINFEKSI → audit `file.upload.infected` + flash karantina manual, tanpa hapus otomatis); komentar paket `malware` diluruskan.
- Audit & versi: `SECURITY_AUDIT` temuan 1–4 ditandai TERTUTUP; `project/*.json` → `0.5.13`; `SALES_READINESS` delta v0.5.12/13.
- Go-Live: seperti v0.5.12 + verifikasi auditor ditolak POST /tasks & /tasks/{id}/done (403), unggah 1 berkas dengan CLAMAV_ADDR diset (audit scan), lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.12] — 2026-11-24 — Dashboard gaya Seven + kunci guard tulis auditor
- Dashboard /app ditulis ulang menyerupai referensi Seven (clean-room, tanpa aset tema berbayar): strip atas + tombol Klien/Permohonan Baru, daftar Permohonan, kartu gelap Permohonan Aktif, Klien + avatar tim, Pendapatan + donat, Sorotan jujur (selesai bulan ini, rata-rata hari, akta, piutang), Agenda Hari Ini + strip minggu, kartu Unggulan, banner Upgrade Paket (tier nyata LITE/PRO/ENTERPRISE), grafik aktivitas + Invoice Terakhir, tabel Statistik Permohonan (anggaran nyata + progres checklist + status), promo Invoice Manager, peta Gantt Tugas Aktif (bentang created→tenggat, tab Hari/Minggu/Bulan fungsional). Semua angka dari query nyata, fail-open seperti sebelumnya. Kartu Perlu Tindakan/Serah & peringatan MFA/password dipertahankan.
- Guard tulis (temu audit SECURITY_AUDIT): `rbac.ReadOnly` (auditor+klien) + `requireWrite`; diterapkan di protocolStatus, retentionTask, dmsBulk, dmsMerge, dmsRestoreVersion; jalur bulk-verify kini wajib PermVerifyIdentity. Unit TestReadOnlyRoles hijau; build/vet/test internal hijau; template 27 file lolos parse.
- Go-Live: seperti v0.5.11 + buka /app (verifikasi strip minggu, Gantt ?trange=day/week/month, kartu tier), verifikasi peran auditor ditolak POST tulis di atas (403), lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.11] — 2026-11-24 — Tautan seed alur kerja + docs deploy PWA/workflow + bersih artefak coverage
- Cakupan: 2 commit sejak v0.5.10 (9a979ef "Bersihkan artefak coverage nyasar (wf)"; 4dc11f1 "PWA + responsif + tautan seed + docs deploy", 2 files, +10/-1 plus hapus wf 42 baris); tanggal dari git log (2026-11-24).
- Tautan seed alur kerja: empty-state kartu Alur Kerja di internal/app/templates/pages2.gohtml (satu baris) kini tombol "Pasang paket standar →" (anchor btn-sm btn-outline-primary ke /dms/checklists) gantikan teks instruksi polos — menutup jalan buntu empty workflow selaras CTA empty-state klien/DMS v0.5.9; tanpa ubah logika workflow/RBAC.
- Docs deploy: docs/DEPLOYMENT_GUIDE.md +9 (poin 12 PWA produksi: wajib HTTPS/secure context, verifikasi instalabilitas curl manifest + MIME + ikon 192/512/maskable + start_url/scope, DevTools Manifest/SW hijau + tombol Install, update SW no-cache + versioning cache saktinotaris-vN; poin 13 workflow engine operasional migrasi 027: pasang template via ⚡ Pasang Standar idempoten office+service_code+version=1, makna status ACTIVE/COMPLETED + PENDING→DONE diaudit workflow.step, backup via deploy/backup/backup.sh tanpa cron tambahan).
- Bersih artefak: hapus file `wf` (42 baris profil coverage nyasar yang ikut ter-commit di v0.5.10); tanpa ubah kode.
- Go-Live: seperti v0.5.10 + verifikasi tombol Pasang paket standar dari kartu Alur Kerja kosong, cek poin deploy 12–13, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.10] — 2026-11-24 — Verifikasi typo status + matriks legal + test workflow
- Typo NEEDS_DOCS→NEED_DOCS (crm.go:131, counter kini benar); normalisasi target requestMove (gate/Move/audit/notif konsisten); klaim rekap SIGNED/ARCHIVED DITOLAK setelah verifikasi (sudah benar).
- Matriks legal: docs/legal/ 4 file (tanpa fabrikasi pasal, semua NEEDS_LEGAL_REVIEW).
- Unit test workflow: 6 test baru internal/workflow (coverage 95,9%), matchStepKey/requestEventTarget 100%.
- Go-Live: seperti v0.5.9 + uji 1 permohonan IN_REVIEW lengkap.
## [0.5.9] — 2026-11-24 — NOTARIUS 4.0 tahap 1-2: audit + BPR + guard tugas + empty CTA
- Cakupan: 1 commit sejak v0.5.8 (cc8ef97 "NOTARIUS 4.0 tahap 1-2: audit + BPR + hardening awal", 11 files, +752/-33); tanggal dari git log (2026-11-24).
- 7 file audit (baca-saja, tanpa ubah kode): docs/audit/REPOSITORY_AUDIT.md + FEATURE_INVENTORY.md + DATABASE_AUDIT.md + API_AUDIT.md + UI_UX_AUDIT.md + SECURITY_AUDIT.md + BUSINESS_PROCESS_AUDIT.md (menggantikan draf/stub lama dengan audit penuh skala FASE 1C).
- BPR design: docs/NOTARIUS_4_0_BPR_DESIGN.md baru (88 baris, status MEMUTUSKAN) — stack dikunci Go + MySQL 8 + Tabler server-render + HTMX (modular monolith); DIPERTAHANKAN service_requests/matter_parties/clients/service_workflow_rules+workflowGate/PPAT 2-buku; DIROMBAK wizard/checklist/enum role/lazy instances tanpa migrasi merusak; TIDAK DIBANGUN tabel matters/parties generik, mesin workflow abstrak baru, REST publik, tema Metronic, modul PPAT baru.
- Guard tugas: taskCreate + taskDone di internal/app/ext.go kini requireStaff (menutup celah tulis tugas oleh peran client, temuan HIGH); temuan sisa (guard tulis retensi/protokol/CMS terlalu luas, dmsBulk verify lewati PermVerifyIdentity, upload tanpa auto malware-scan, masking PII parsial UU PDP) dicatat di SECURITY_AUDIT sebagai tindak lanjut, bukan penahan rilis ini.
- Empty-state CTA: clients_list (tombol Tambah klien pertama) + dms_fields (anchor #field-baru) + dms chain (anchor #rantai-baru).
- Koreksi false alarm: audit ulang membuktikan tidak ada halaman yatim (130 define terpetakan), tidak ada tombol POST buntu (150+ action cocok route), tidak ada filter mati (12 param clients_list → ListAdvanced), klaim office-scope valid (150+ query sampel tak bocor lintas-kantor); draf audit lama yang menandai sebaliknya dikoreksi.
- Tanpa migrasi baru: tanpa ubah skema/migrasi; boot normal tanpa cek schema_migrations tambahan.
- Go-Live: seperti v0.5.8 + verifikasi peran client ditolak POST /tasks dan /tasks/{id}/done, cek CTA empty-state klien/DMS, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.8] — 2026-11-24 — PWA installable + responsif mobile
- Cakupan: 1 commit sejak v0.5.7 (b6341c5 "PWA installable + responsif mobile", 11 files, +141/-2); tanggal dari git log (2026-11-24).
- PWA installable: web/assets/manifest.webmanifest baru (nama SaktiNotaris, start_url /app, scope /, display standalone, tema #0a1428, ikon 192/512 + maskable) diserve via GET /manifest.webmanifest (MIME application/manifest+json, cache 1 jam); service worker web/assets/sw.js baru diserve via GET /sw.js (scope root agar mencakup seluruh origin, Cache-Control no-cache agar update tak macet di perangkat); route + handler di internal/app/app.go (pwaManifest/pwaSW/offlinePage); ikon 192/512/maskable + apple-touch-icon diturunkan dari logo; head PWA (theme-color, manifest, apple-touch-icon, mobile-web-app-capable, registrasi SW best-effort saat load) di partials.gohtml (app) + public.gohtml (halaman publik); tanpa ubah auth/RBAC/skema.
- Offline jujur + hemat: GET /offline (template offline.gohtml baru 19 baris) menjelaskan aplikasi butuh koneksi karena data tersimpan di server kantor, bukan di perangkat + tautan Coba lagi/Beranda; SW network-first untuk navigasi HTML (data selalu segar, jatuh ke cache lalu /offline bila putus) + cache-first untuk /assets/* (cepat + hemat kuota); halaman privat (/app, /clients, …) TIDAK di-cache demi keamanan data kantor; precache /offline + Tabler + ikon; skipWaiting + claim + bersih cache versi lama.
- Responsif mobile: CSS ≤576px di partials (form .d-flex wrap, tombol wrap rata tengah, judul 1.25rem) + flex-wrap di form aksi daftar permohonan (registers.gohtml) agar tak luber di layar kecil.
- Go-Live: seperti v0.5.7 + verifikasi prompt install (Chrome Android / Add to Home Screen iOS), buka /offline langsung, matikan koneksi lalu navigasi (harus jatuh ke /offline, bukan error), pastikan halaman privat tak tersaji dari cache saat luring, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.7] — 2026-11-24 — Bug konversi kedaluwarsa terbalik + smoke rute + suite 24/24 live
- Cakupan: 1 commit sejak v0.5.6 (2116fd2 "v0.5.7: bug konversi kedaluwarsa + smoke rute baru", 4 files, +170/-1); tanggal dari git log (2026-11-24).
- Bug konversi kedaluwarsa terbalik (temuan eksekusi, bukan review): convertOnce di internal/finance/quotation.go membandingkan `SELECT ? > CURDATE()` — logika terbalik sehingga penawaran lewat valid_until lolos konversi, sedangkan penawaran masa depan justru ditandai EXPIRED; diperbaiki satu baris menjadi `? < CURDATE()`; live test FAIL → PASS. Pelajaran proses: inversi satu operator lolos review v0.5.6 dan hanya tertangkap saat test dieksekusi melawan DB live — eksekusi, bukan baca kode, yang membuktikan kebenaran.
- Smoke + suite live: 24/24 rute baru terdaftar (smoke tanpa login, tanpa 404/500); suite integrasi 24/24 PASS 0 FAIL live (naik dari 23/23 — satu test baru).
- Test quotation+serah baru: tests/quotation_integration_test.go baru (157 baris, TestQuotationExpireAndConvertWithHandover): jalur 1 DRAFT→SENT→EXPIRED via ExpireOverdueQuotations (tanggal dilewatkan via UPDATE SQL, tanpa API pemalsu tanggal); jalur 2 convert→invoice ISSUED + quotation ACCEPTED (invoice.quotation_id tertaut); serah akta migrasi 031 via deed_handovers mentah + verifikasi penerima/catatan; cleanup targeted urutan FK terbalik.
- Docs v0.5.6 (entri CHANGELOG + RELEASE_NOTES, ditulis di commit ini).
- Go-Live: seperti v0.5.6 + uji konversi penawaran masa depan (harus jadi invoice ISSUED, bukan EXPIRED) dan penawaran lewat tanggal (harus ditolak + EXPIRED), lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.6] — 2026-11-24 — Penawaran kedaluwarsa otomatis + tanda terima serah cetak
- Cakupan: 1 commit sejak v0.5.5 (b07dc16 "v0.5.6: penawaran kedaluwarsa + tanda terima serah cetak", 9 files, +157/-3); tanggal dari git log (2026-11-24).
- Penawaran kedaluwarsa otomatis (lazy-expiry): IsExpired(validUntil, today) di internal/finance/quotation.go (format YYYY-MM-DD, kosong/tak valid = false, hari-H belum kedaluwarsa selaras `valid_until < CURDATE()`) + ExpireOverdueQuotations office-scoped (satu UPDATE bulk SENT→EXPIRED, DRAFT tak tersentuh, transisi valid menurut quotTransitions, audit agregat oleh pemanggil); dipicu di titik list GET /quotations (internal/app/quotations.go, audit quotation.expire satu baris bila n > 0, bukan di convert agar tak dobel catat dengan guard per-baris convertOnce); unit test internal/finance/quotation_expire_test.go baru (10 kasus: lewat sehari/jauh, hari-H, masa depan, kosong, tak valid, format salah, spasi).
- Tanda terima serah cetak per baris: GET /deeds/{id}/handover/{hid} (route app.go + handler deedHandoverReceipt di ext.go + template handover_receipt di billing.gohtml 22 baris + tombol Cetak per baris di app2.gohtml); guard canViewDeed + office-scope (deed + handover + offices), 404 bila id/hid tak valid atau beda kantor, audit deed.handover.receipt; kode verifikasi teks 16 heks upper SHA-256 atas kantor|akta|serah|nomor|penerima|waktu|catatan (referensi integritas internal, dicocokkan manual dengan riwayat serah di detail akta); tanpa klaim QR (QR hanya /qr/inv, /verify hanya INV/DEED — slip menyatakan eksplisit belum dapat dicek via /verify); kop kantor + kolom penerima/tanggal/pencatat/catatan + blok tanda tangan ganda + tombol Cetak (window.print).
- Docs v0.5.5 (entri CHANGELOG + RELEASE_NOTES, ditulis di commit ini).
- Go-Live: seperti v0.5.5 + buka /quotations untuk picu lazy-expiry (verifikasi SENT lewat valid_until → EXPIRED, DRAFT tak berubah), cetak 1 tanda terima via tombol Cetak di riwayat serah detail akta, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.5] — 2026-11-24 — Tutup lifecycle akta SIGNED→ARCHIVED + uji integrasi live 23/23
- Cakupan: 1 commit sejak v0.5.4 (a325833 "v0.5.5: tutup lifecycle akta + uji integrasi live 23/23", 5 files, +59/-3); tanggal dari git log (2026-11-24).
- Arsip minuta final (tutup lifecycle): POST /deeds/{id}/archive SIGNED→ARCHIVED (route app.go + handler deedArchive di ext.go + CanArchive + kartu "Arsip Minuta Final" di app2.gohtml hanya untuk SIGNED); guard PermApproveDeed, hanya dari SIGNED (ARCHIVED yang sudah arsip → 409, selain itu → 400), UPDATE … WHERE status='SIGNED' anti-race (RowsAffected 0 → 409), audit deed.archive; tanpa hapus data, tanpa ubah minuta (hanya kolom status); menutup rantai lifecycle IN_REVIEW→APPROVED→IN_PROGRESS→SIGNED→ARCHIVED di atas advance auto-step/rantai status, serah terima, penawaran, jadwal baca, dan widget serah dari v0.5.3–v0.5.4.
- Verifikasi live + docs: migrasi 026+029+030+031 terverifikasi di test DB; suite integrasi 23 PASS 0 FAIL live; Docs v0.5.4 (entri CHANGELOG + RELEASE_NOTES).
- Go-Live: seperti v0.5.4 + arsipkan 1 akta SIGNED → ARCHIVED via kartu Arsip Minuta Final, verifikasi tolak arsip non-SIGNED (400) + arsip ganda (409), lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.4] — 2026-11-24 — Rantai status IN_REVIEW→APPROVED→IN_PROGRESS + serah terima + penawaran→invoice
- Cakupan: 3 commit sejak v0.5.3 (7a0923f "v0.5.3: auto-step instances, export/import template, docs rilis"; cabdf99, 670850d, d4bbf98; 21 files, +1730/-7); tanggal dari git log (2026-11-24).
- Kebersihan template + kunci unik (cabdf99): bersihkan 12 template PT-DIRIAN ganda → 1 (semua records MISSING, aman), refresh ke 8 item standar + isi ulang records 13 permohonan; migrasi 029 UNIQUE KEY (office_id, service_code) cegah kambuh; test dms_checklist_port + workflow_match baru.
- Bisnis selaras realita (670850d): advanceOnEvent — akta disahkan → IN_PROGRESS, serah tercatat → COMPLETED (hormati CanMove, fail-open, audit request.move auto:event); tanda terima serah akta (migrasi 031 deed_handovers: tabel + endpoint POST /deeds/{id}/handover + riwayat di detail akta + guard notaris); penawaran resmi (migrasi 030 quotations: tabel + konversi → invoice ISSUED PPN 11% anti-overpay + kartu Penawaran di detail permohonan + halaman /quotations).
- Tutup jalan buntu APPROVED (d4bbf98): rantai otomatis deed_approved IN_REVIEW→APPROVED→IN_PROGRESS berurutan (masing-masing hanya bila CanMove, diaudit request.move); jadwal pembacaan terikat akta (lunak, non-blokir: janji temu via request_id di detail akta + teks peringatan, tak pernah blokir approve); widget serah dashboard (akta APPROVED/SIGNED tanpa handover LIMIT 5 + count serah hari ini) + rekap serah bulan berjalan di laporan; verifikasi alur statis docs/ops/ALUR_UJI_REALITA.md baru (352 baris, rantai POST tanpa eksekusi DB, label 27 paket/9 konsep dipakai ulang dari v0.5.1).
- Go-Live: seperti v0.5.3 + pastikan migrasi 029–031 jalan otomatis saat boot (cek schema_migrations), verifikasi rantai (IN_REVIEW → APPROVED → IN_PROGRESS saat akta disahkan), catat serah 1 akta, buat penawaran → Setujui jadi invoice ISSUED, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.3] — 2026-11-24 — Auto-step workflow instances + export/import template + docs rilis
- Cakupan: 1 commit sejak v0.5.2 (7a0923f "v0.5.3: auto-step instances, export/import template, docs rilis", 8 files, +555/-0); tanggal dari git log (2026-11-24).
- Auto-step DONE dari kejadian nyata: workflow_instance.go +160 (autoWorkflowStep generik keyword "draf"/"sah"/"syarat"/"akta"/"lapor" + autoWorkflowSyarat + workflowActorName) + wiring app.go/ext.go/dms.go; draf dibuat → step "draf" DONE, akta disahkan → "sah" DONE, checklist lengkap (semua VERIFIED/RECEIVED) → "syarat" DONE, ppatAdvance AKTA_JADI/LAPOR_BPN → "akta"/"lapor" DONE; tiap penandaan diaudit workflow.step, idempoten, majukan current_step/COMPLETED, fail-open tanpa blokir alur utama.
- Export/import JSON checklist+workflow antar-kantor: dms_checklist_port.go baru 343 baris (GET /dms/checklists/export attachment office-scoped + POST /dms/checklists/import; batas 2MB, 100 paket, 200 item/paket, 100 workflow, 100 langkah); idempoten (service_code + nama yang sudah ada dilewati); kartu Portabilitas Antar-Kantor di dms.gohtml +6; audit checklist.export/import; strict flash redirect 303 ke /dms/checklists; route di app.go +22/ext.go +6.
- Docs & ops: entri CHANGELOG + RELEASE_NOTES v0.5.2 (ditulis di commit ini); TEST_STRATEGY live 23/23; backfill audit_logs.office_id 532 baris.
- Go-Live: seperti v0.5.2 + verifikasi auto-step (buat draf → step draf DONE, sahkan → sah DONE, lengkapi checklist → syarat DONE) dan uji export/import JSON antar-kantor, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.2] — 2026-11-24 — Workflow instances live + docs rilis
- Cakupan: 1 commit sejak v0.5.1 (29058ed "v0.5.2: workflow instances live + docs rilis", 12 files, +748/-7); tanggal dari git log (2026-11-24).
- Workflow instances live: seed 3 template workflow (PT/AJB/Kuasa) via tombol seed checklist (internal/app/seed_catalog.go +48); auto-instance saat permohonan dibuat + kartu Alur Kerja + tombol maju (internal/app/workflow_instance.go baru 319 baris + wiring app.go/ext.go/dms.go + pages2.gohtml); RBAC per langkah, audit step, fail-open aman.
- Test integrasi workflow 23/23 live: internal/app/workflow_instance_test.go baru (unit) + tests/workflow_integration_test.go baru; TERVERIFIKASI LIVE 2026-11-24 `go test ./tests/ -count=1 -v` dengan NOTARYOS_TEST_DSN ke DB notaryos_test (migrasi 001–028): 23/23 PASS, 0 FAIL, cleanup bersih; docs/TEST_STRATEGY.md diperbarui (status CI-vs-lokal + catatan live).
- Docs & ops: CHANGELOG + RELEASE_NOTES v0.5.1; docs/ops/BACKFILL_AUDIT_OFFICE.sql baru (138 baris, panduan DBA backfill audit_logs.office_id).
- Go-Live: seperti v0.5.1 + klik seed checklist untuk pasang 3 template workflow, verifikasi kartu Alur Kerja + tombol maju per permohonan (RBAC per langkah), lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.1] — 2026-11-24 — NOTARIUS 3.0 tahap 1-4 + workflow engine, audit office_id, CI
- Cakupan: 3 commit sejak v0.5.0 (75b89f0 tahap 1-3, dc8ee0d tahap 1-4, 68af938 lanjutan; 34 files, +2036/-215); tanggal dari git log (2026-11-24).
- Fondasi matter + workflow gate (75b89f0): migrasi 026 (matter_parties, service_workflow_rules + seed, wills.register_no unik); internal/app/wf_rules.go baru (workflowGate generik gantikan if ad-hoc, hormati mode ketat); multi-pihak tambah/hapus per matter + tampil di akta; 9 bug audit diperbaiki (counter, link, guard gov/appointment/checklist/booking); deedSign set SIGNED; approve retry bedakan sumber 1062; seed checklist HUTANG/PK/SEWA + template Wasiat + test (seed_catalog_test.go).
- BPR + finalisasi (dc8ee0d): tahap 1 audit (38 paket, 277 route, 127 template, 98 tabel, 11 state machine); tahap 2 BPR (Matter=multi-pihak, Party=clients master, workflow=aturan per layanan); tahap 4 uji E2E lulus + 8 docs NOTARIUS_3_0_* baru (ARCHITECTURE, BUSINESS_PROCESS, DATABASE_ERD, DEPLOYMENT, LEGAL_COMPLIANCE, SERVICE_CATALOG, USER_GUIDE, WORKFLOW_MATRIX) + label 27 paket/9 konsep.
- Lanjutan engine + audit + CI (68af938): migrasi 027 (workflow_templates/steps/instances/states + package internal/workflow teruji); migrasi 028 (audit_logs.office_id + index; OfficeID di 12 jalur kritis); CI baru .github/workflows/ci.yml (build/vet/unit + integrasi MySQL non-blocking); docs/TEST_STRATEGY jujur.
- Go-Live: seperti v0.5.0 + pastikan migrasi 026–028 jalan otomatis saat boot (cek schema_migrations), verifikasi gate workflow per layanan + multi-pihak di akta, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.5.0] — 2026-11-23 — Produksi perdana, 5 penahan go-live tertutup
- RILIS PRODUKSI PERDANA: v0.5.0 menutup 5 penahan go-live terakhir (commit 18b3463 "produksi perdana - 5 PR kritis tertutup", 19 files, +727/-50).
- Backup: GPG streaming tanpa plaintext — mysqldump di-pipe gzip | gpg --encrypt ke GPG_RECIPIENT (tanpa gpg/resipien backup ditolak agar tidak ada plaintext baru); kredensial via MYSQL_PWD env bukan -p di argv/ps (portabel Linux + Git Bash, deploy/backup/backup.sh + restore.sh); tombol "Hapus file plaintext lama" di /office (POST /office/backup/purge-plaintext, konfirmasi ganda + audit backup.purge-plaintext) setelah verifikasi restore .sql.gz.gpg (gpg --decrypt | gunzip | mysql); docs compliance 32_BACKUP_DISASTER_RECOVERY diperbarui.
- PPAT: gate checklist strict + larang resi fiktif — checklist wajib lolos sebelum register/resi, resi SLA BPN hanya dari data nyata (tanpa nomor/tanggal palsu).
- Payment: office-scope + test isolasi — query pembayaran/invoice dikunci office_id; tests/integration_payment_scope_test.go baru memastikan isolasi antar-kantor.
- Race: booking serial, versi terkunci, approve bedakan 1062 — slot booking diproses serial anti-double-book, versi dokumen terkunci saat approve, error duplikat 1062 dibedakan dari gagal umum.
- Test jujur: fixture dummy, 22 uji nyata, skip eksplisit + docs CI-vs-lokal — fixture repo internal/ocr/testdata/dummy_ktp.png (KTP PALSU "CONTOH SAJA"/NIK nol, regenerasi via generate_dummy.go) gantikan path absolut mesin pribadi; 22 uji nyata internal/ocr (ParseKTP/KK/NPWP + grade bounds + Classify/Noop selalu hijau; TestTesseractExtract_Fixture hanya jalan dengan NOTARYOS_TEST_TESSERACT=1 + tesseract lang ind, selebihnya SKIP eksplisit); tests/ integrasi MySQL SKIP eksplisit via TestMain tanpa DSN (exit 0, BUKAN bukti hijau); status jujur CI-vs-lokal didokumentasikan di docs/TEST_STRATEGY.md.
- Go-Live: seperti v0.4.8 + pastikan backup .gpg terbaru bisa di-restore, purge plaintext lama, verifikasi gate PPAT strict + payment scope, lalu uji 1 permohonan. Detail: docs/DEPLOYMENT_GUIDE.md.
## [0.4.8] — 2026-11-23 — Setup wizard, audit login, label form, strict UX
- Setup wizard sekali-pakai: GET/POST /setup aktif hanya bila tabel users kosong (0 baris), selebihnya redirect ke /login anti-ambil-alih; rate-limit + transaksi anti-race (cek ganda sebelum validasi dan di dalam transaksi); fail-closed bila DB nil/query error (internal/app/setup.go baru 153 baris + route di app.go/ext.go).
- Audit login: audit login gagal / MFA gagal / logout / MFA-sukses + lockout terverifikasi.
- Form & strict UX: 12 label form + autocomplete (login.gohtml + dms/ops/registers), strict redirect 303 + anchor checklist.
## [0.4.7] — 2026-11-23 — PPAT terkait, search global, empty CTA, docs rilis
- PPAT terkait: kartu register PPAT di detail permohonan (JOIN ppat_register→deed_drafts.request_id, scope office_id, ORDER BY id DESC).
- Search global: hasil search tambah PPAT (akta_no/jenis/penjual/pembeli/sertifikat, limit 10) + tugas (title, limit 10), scope office_id.
- Empty-state CTA: 6 empty-state dapat CTA (seed 1-klik, anchor form) di app2/dms/ops/pages2/registers.
- Docs: CHANGELOG + RELEASE_NOTES v0.4.6.
## [0.4.6] — 2026-11-23 — Aktivasi kantor + filter + audit scope + SEO responsif
- Aktivasi & Filter: kartu Aktivasi Kantor x/5 di /office (template checklist, template dokumen + approved, tarif/uji transaksi via invoice atau permohonan, uji 1 permohonan, mode ketat diketahui; fail-open 0 bila tabel belum termigrasi) + filter status permohonan /requests (pertahankan client + Reset) + filter status + jenis akta /deeds (kind difilter di Go cocok persis ENUM, aman injeksi) + badge jatuh tempo invoice LEWAT N hari + tgl Jt (overdue di atas, partisi stabil tanpa ubah ORDER BY store).
- Keamanan scope: 8 kebocoran office-scope ditutup — feed audit dashboard + /audit + /audit/export WHERE office (aktor NULL lolos), booking DISETUJUI/tolak UPDATE ... AND office_id, spesimen DMS AND office_id, deed detail props/template/timeline (versions JOIN deed_drafts, approval, signatures) AND office_id, invoice_lines JOIN invoices cek office; template yatim "documents" dihapus dari app2.gohtml.
- SEO/Responsif/Cetak (dipakai ulang v0.4.4/v0.4.5): robots (Allow /docs /verify, Disallow /portal /admin) + llms.txt live dari katalog, canonical + og:url absolut, FAQ JSON-LD fallback; responsif 5 halaman (table-responsive, flex-wrap, grid BO, deedview anti-luber); CSS print global + .no-print; audit CSV /audit/export (BOM + 1000 baris) + strict UX flash.
- Operasional: timer pengingat harian 07:00 WIB via deploy/reminder/run-reminder.sh (idempoten dengan ticker + tombol manual); backup DB --no-tablespaces + backup BERKAS backup_files.sh (drill lolos); MFA warning peran berhak wasiat tanpa blokir login; cookie sesi MaxAge 43200 + HttpOnly + SameSite + Secure konsisten.
- Docs: .env.example 49 kunci terdokumentasi (kanonis NOTARYOS_S3_* menang atas alias lawas, SEED_SK/ADDR/PHONE/EMAIL/ADMIN_NAME, DB_DSN, NOTARYOS_CHAIN_KEY, CLAMAV_ADDR, READ_ONLY, FILES_BACKUP_DIR/RETENTION, GPG_RECIPIENT, REMINDER_BASE_URL/USER/PASS); tanpa ubah skema/migrasi.
## [0.4.5] — 2026-11-23 — Timer pengingat + cetak rapi + MFA warning + cookie flags
- Pengingat otomatis: systemd timer+service harian 07:00 WIB via deploy/reminder/run-reminder.sh (login-CSRF localhost, tolak BASE non-localhost, kredensial di /etc/notaryos/reminder.env 0600, akun layanan office_admin tanpa MFA); idempoten berdampingan dengan ticker in-process + tombol manual; panduan langkah 10 baru di docs/DEPLOYMENT_GUIDE.md.
- Cetak rapi: CSS print global di partials (sembunyikan sidebar/form/tombol, anti-putus baris, margin 12mm) + .no-print di revisi/riwayat akta, breadcrumb kuitansi, halaman docs HowTo, dan konsep blanko PPAT.
- MFA warning: banner dashboard + halaman /mfa untuk peran berhak wasiat (notary/super_admin/substitute_notary/auditor) yang belum enroll TOTP (peringatan saja, tanpa blokir login); halaman MFA tampilkan status Enabled.
- Cookie flags: MaxAge 43200 sesi login/MFA konsisten + HttpOnly + SameSite + Secure di logout, cookie MFA, dan acting-office cookie.
- Drill backup DB+files lolos; audit SEO/responsif; sweep TODO (docs/dms/API_AND_ROUTES.md, docs/integration/CONTINUATION_STATE.md).
## [0.4.4] — 2026-11-23 — SEO dinamis + responsif + audit CSV + strict UX flash + cookie flags
- SEO dinamis: robots (Allow /docs /verify, Disallow /portal /admin) + llms.txt live dari katalog services (tak bisa drift dari sitemap/PSEO); canonical + og:url absolut (fallback notarius.example untuk localhost); FAQ JSON-LD fallback bila syarat kosong.
- Responsif 5 halaman: table-responsive info akta, flex-wrap form ubah-status/invoice, grid col-md form BO, deedview overflow anti-luber.
- Audit CSV: GET /audit/export (guard PermAuditView, filter q opsional, BOM + 1000 baris) + tombol Ekspor CSV di halaman audit.
- Strict UX flash: mode ketat checklist gagal → redirect 303 ke #checklist dengan flash (bukan 400 teks); inquiry→permohonan tolak 409 bila status bukan BARU + scope office_id saat update DIPROSES.
- Keamanan: cookie sesi MaxAge 43200 + flags konsisten di logout/MFA/acting-office; backup DB tambah --no-tablespaces.
- Infra rilis (dipakai ulang dari v0.4.3/v0.4.2): SLA override JSON per kantor + papan SLA + widget 5 permohonan mendesak; booking DISETUJUI → tugas persiapan otomatis; wasiat hardening (gate deed/portal/sidebar/feed); mapping 35 kode layanan + test; migrasi 025 indeks (MySQL-8 safe, idempoten); S3 env fix (kanonis NOTARYOS_S3_* menang); backup BERKAS backup_files.sh; USER_MANUAL + panduan uji.
## [0.4.2] — 2026-11-24 — Pengerasan + SLA + wasiat + infra rilis (di atas 0.4.0, tanpa ubah skema bisnis)
- Layanan & Katalog: mapping 35 kode layanan + test (deedTemplateKeyword/serviceDeedKind/corpEntityOf case-insensitive + trim, alias lama PT-PERUBAHAN/YAYASAN-PENDIRIAN/WASIAT-UMUM, 3 bundel BUNDEL-PT-OSS/CV-NIB/AJB-BALIKNAMA); repair kategori PPAT; papan kesiapan jual per layanan + template konsep (dari v0.4.1, dipakai ulang).
- OCR & DMS: tanpa ubah OCR enterprise 0.4.0 (dipakai ulang); DMS + widget dokumen overdue top-5 di dashboard (OverdueDocs, best-effort, gagal query = widget disembunyikan).
- Akta & Register: wasiat hardening — deedDetail gate kind 'Will' (hanya willReader/notaris + auditor baca), portal kecualikan Will (portalDeedID + daftar akta portal), sidebar /wills hanya deed.approve/auditor; wizard wasiat (+ AJB dipakai ulang); draf 1-klik tidak berubah.
- Keuangan & Laporan: rekap per kategori + top 5 layanan + papan SLA; override SLA per kantor via /office sla_days_json (JSON {"PPAT-AJB": 5, "default": 10}, rusak ditolak 400, kosong = bawaan); ServiceOverdue/ServiceSLAFor honours override (fail-open ke ServiceSLA); dashboard widget 5 permohonan paling mendesak.
- Portal & Notifikasi: booking DISETUJUI → tugas persiapan otomatis di /tasks (best-effort, tanpa ubah skema/status flow); WA reminder H-1 dipakai ulang (hanya bila gateway dikonfigurasi, tanpa klaim otomatis); portal sembunyikan wasiat (lihat Akta & Register).
- Keamanan: PII masking (maskNIKDisp/redactNIKDisp + test, hanya 4 digit terakhir tampil, NIK penuh tak pernah bocor); rate-limit upload 30/mnt + OCR 20/mnt per IP (staf batch aman; loginLimiter tak berubah); wasiat gate (lihat Akta & Register); tanpa ubah auth/RBAC.
- Migrasi DB 025_indeks.sql (idempoten, jalan otomatis saat boot): 5 CREATE INDEX tanpa IF NOT EXISTS (MySQL 8 tak mendukung — duplikat 1061 ditoleransi runner): idx_req_office_status, idx_deed_request, idx_deed_office_status, idx_checkrec_req_status, idx_ppat_office_status. Tanpa ubah kolom/tabel/seed/drop. S3 env fix: kanonis NOTARYOS_S3_* menang, alias S3_* lama tetap jalan. Backup BERKAS: backup_files.sh (rsync + verifikasi count + symlink latest + retensi, SKIP otomatis bila S3; proteksi via versioning + sync off-bucket).
- Go-Live: backup DB + backup BERKAS → deploy biner → restart (migrasi otomatis incl. 025) → cek schema_migrations + SHOW INDEX → uji 1 permohonan (lihat docs/DEPLOYMENT_GUIDE.md).
- Docs: USER_MANUAL baru (alur staf/notaris/keuangan/klien + aktivasi 10 langkah), panduan uji + release notes v0.4.0 + template konsep + kesiapan jual (dari v0.4.1).
## [0.4.0] — 2026-11-23 — OCR enterprise + DMS lengkap + PPAT + bundel publik
- Layanan & Katalog: request form pintar + optgroup kategori, draf 1-klik dari permohonan, publik layanan detail + 3 paket bundel (PT+OSS, AJB+Balik Nama, CV+NIB), wizard korporat/AJB/wasiat, docs 8 langkah + checklist cetak + panduan uji.
- OCR & DMS: OCR enterprise (quality gate + preprocessing + voting multi-engine + parser KTP/KK/NPWP + cek konsistensi antar-dokumen); DMS preview universal (PDF/gambar/teks), dipakai-di-mana per berkas, verifikasi 2-kolom (checklist vs berkas), SLA + retensi per dokumen, seed 23 paket checklist, mode ketat per kantor.
- Akta & Register: Todo↔akta (preview + edit dari daftar tugas), preview semua draf di daftar deed, jenis baru Firma/Koperasi + 7 jenis PPAT (AJB, Hibah, TukarMenukar, APHB, Inbreng, SKMHT, APHT), register PPAT terpisah (2 buku) + blanko bernomor + resi SLA BPN.
- Keuangan & Laporan: uang muka/DP per invoice, tarif otomatis dari katalog saat buat invoice, laporan rekap per kategori + top 5 layanan + kepatuhan SLA.
- Portal & Notifikasi: timeline status permohonan di portal klien, notifikasi WA manual per permohonan (template + audit, tanpa klaim otomatis).
- Keamanan: PII masking (NIK/NPWP/tanggal lahir) di daftar + preview + log sesuai peran; tanpa perubahan auth/RBAC.
- Migrasi DB 021–024 (idempoten, jalan otomatis saat boot via tracker schema_migrations): 021 register PPAT + 6 layanan PPAT; 022 jenis Firma/Koperasi + layanan Inbreng; 023 flag mode ketat + slot SLA per kantor; 024 kategori 'ppat' + 3 layanan bundel. Tanpa DROP/ubah data pengguna (INSERT IGNORE + CREATE TABLE IF NOT EXISTS).
- Go-Live: backup DB → deploy biner → restart (migrasi otomatis) → ⚡ Pasang Standar di /dms/checklists → ⚡ Pasang 8 Konsep di /templates → Approve template → uji 1 permohonan (lihat docs/DEPLOYMENT_GUIDE.md).
## [Ops-Growth] — 2026-11-22 — semua ide fitur non-SaaS (dibuktikan E2E + integrasi)
- CRM: skor kelengkapan profil, timeline 360 (tagihan/janji/berkas/verifikasi), spesimen TTD pembanding visual.
- Keuangan: rekonsiliasi bank CSV + automatch eksplisit, anggaran vs realisasi, laba per layanan, invoice tertaut permohonan.
- Operasi: inquiry→permohonan 1 klik, peringatan konsistensi korporat + org chart cetak, gate pra-pengesahan akta, paket ZIP akta, berkas tertaut akta, 3-way template, antrean legalisasi + estimasi, tindak lanjut gov, review + pembukaan wasiat bersaksi, tugas berulang + tautan konteks + refLink, retensi→tugas, backup mysqldump 1 klik, mode darurat baca-saja (READ_ONLY=1), kalender 14 hari, kartu notaris + banner kata sandi di dasbor, celah nomor repertorium + label QR, kuitansi portal + notifikasi berkas baru.
- Pengingat: ultah, identitas kedaluwarsa, review wasiat tahunan, ringkasan pagi, SLA per layanan.
- Keamanan: sesi catat IP/UA + notifikasi perangkat baru (login biasa + MFA).
- Migrasi 019. Bukti: ops_growth.py nihil gagal + integrasi MySQL + regresi penuh.
- Batasan jujur: H-1 WA aktif hanya bila gateway dikonfigurasi; OCR search sudah ada (dipakai ulang); kata sandi belum ada alur ganti mandiri (banner + admin reset).
- Lockout: 5x gagal/15 mnt → kunci 15 mnt per email lintas IP; `login_attempts` aktif dipakai; sukses membersihkan riwayat; pesan generik; audit `login.locked`.
- Cookie CSRF → `HttpOnly`; token pratinjau draf HMAC → kedaluwarsa 24 jam.
- Bukti: curl 6x salah → kunci tampil; integrasi MySQL PASS; E2E growth/cms/matrix/fase1a-b/fase2-3/wizard/merge/interact/confirm SEMUA HIJAU.
- Lihat `docs/SECURITY_HARDENING.md`; sisa deploy: HTTPS + COOKIE_SECURE, pen-test, race-CI.
- Publik: kalkulator estimasi transparan (DB services+price_items, bukan harga final), konsultasi masuk → staf, booking slot berkuota → janji temu + klien tamu, tim/galeri/testimoni terverifikasi, pencarian situs, arsip artikel, i18n ID/EN (fallback ID), JSON-LD Notary, banner pengumuman, mode pemeliharaan (503 anonim, staf bypass), pageview internal tanpa tracker.
- Admin: inbox konsultasi + status, slot + keputusan booking, tim/galeri/testimoni (terbit wajib bukti verifikasi), versi konten + rollback, dasbor kualitas (keterbacaan + SEO), statistik kunjungan, ekspor ZIP markdown, pratinjau draf bertoken HMAC.
- Integrasi jujur: CTA layanan lama → /konsultasi + /kalkulator (ganti /login); migrasi 018; izin baru website.inquiries/engagement.manage.
- Perbaikan: duplikat rute /layanan dihapus (pakai hub pSEO yang sudah ada + syarat).
## [Fase-8] — 2026-11-22 — Enterprise CRM + DMS lanjutan (uncommitted → verifikasi)
- Migrasi 016_client_crm + 017_dms_enterprise (idempoten) teraplikasi di DB prod & test.
- CRM: pencarian lanjutan, statistik, catatan, tandai inkonsisten (alasan wajib), pratinjau/penggabungan duplikat, ekspor CSV.
- Korporat: referensi legal manual (no AHU/OSS), taut pemegang saham→klien.
- DMS: field kustom tervalidasi, pencarian lanjutan + pagination + ekspor CSV, aksi massal, banding versi, matriks persetujuan bertingkat (gate APPROVED), pratinjau watermark + audit, analitik + kuota (blok 507 + pesan jujur), ekspor ZIP per kantor, penegakan kerahasiaan di preview/unduh/bagi, retensi-notify tanpa hapus otomatis.
- Template: library bulk/pagination/filter tanggal-MIME-urut, dashboard kuota, lisensi informasional, linimasa akta.
- Bug diperbaiki (dengan tes): Schedule menyimpan UTC sementara pembanding WIB → simpan waktu dinding lokal (TestRemindersRun flake zona waktu).
- Smoke: 11/11 rute baru 200; go vet bersih; integrasi MySQL penuh (lihat bawah).
- Build fix: 3 handler hilang (deedApprove, deedToReview, govCheck) diimplementasi + route + audit; `go vet/build` hijau.
- F-009 COMPLETED: beneficial_owners (migrasi 008) + UI + validasi TPPU + PEP flag + test integrasi.
- F-014 COMPLETED: serah-terima wasiat (handover notaris-only + audit + UI + test ganda-gagal).
- F-015/F-023 COMPLETED: aksi Review/Sahkan di daftar akta, toggle checklist AHU/OSS per-item.
- Hardening: HSTS + Permissions-Policy, session SQL + cleanup per-jam, seed idempoten, Makefile migrate 001-008.
- F-022 COMPLETED (honest): adapter Tesseract lokal + provenance + fallback Noop jujur + docs instalasi; tanpa kunci AI eksternal (by design).
- Test: 10 paket unit PASS + validate via rename (AV) PASS + 8 integrasi MySQL (2 baru) siap; fitur 28/28 = 100%.
## [0.2.0] — 2026-11-20 — Sprint 2 (continuous execution)
- Seed katalog: 22 layanan + migrasi 005/006; runner Go idempoten (count 0).
- Keamanan: rate-limit login per-IP (diuji 10→429), CSRF semua POST, MFA TOTP stdlib + alur login 2 langkah, enkripsi NIK AES-GCM.
- Domain: identitas + verifikasi manusia, perwakilan, korporat + saham + pengurus, janji temu, template editor + klausul + approval, upload privat + OCR jujur, portal terisolasi, wasiat akses-terbatas, invoice multi-baris, PDF ekspor DRAFT.
- Bug diperbaiki dari smoke test: kolom invoice, DECIMAL→int64, kunci akta APPROVED, limiter per-IP.
- Test: 6 integrasi MySQL asli PASS + 9 paket unit PASS. Fitur: 26/28 (93%).
## [0.1.0] — 2026-11-20 — Fondasi v1 (greenfield)
- Repo kosong diaudit (INITIAL_AUDIT); diputuskan stack Go + MySQL + Tabler.
- 4 migrasi MySQL (35 domain), seed roles/permissions, kebijakan retensi.
- Auth bcrypt + sesi, RBAC 9 peran/19 izin, middleware keamanan.
- Domain: users, clients (+duplikat), requests (workflow), deeds (+repertorium/protokol/legalisasi),
  finance (invoice/PPN/pembayaran), docengine, ocr interface, gov asistensi, storage privat, workers.
- 17 halaman Tabler + HTMX; dashboard/laporan real-query.
- Unit test 7 paket hijau; `go vet` + `go build` bersih.
- Deploy: nginx, systemd, mysql init, backup/restore GPG.
