# UI/UX BACKLOG — sisa jujur (tutup 2026-11-27)

Semua item di bawah sudah ditutup dengan bukti otomatis di `docs/qa/` dan
`docs/screenshots/uiux/`. Tidak ada commit/push yang dilakukan dari sesi QA ini.

P0 (fungsional):
- [x] Jalankan INTERACTION_TESTS 1-12 di browser sungguhan, isi hasil.
  → SELESAI: `qa/INTERACTION_TESTS.md`, 15/15 PASS via `scripts/qa_shots/interactions.py`.
- [x] Isi VISUAL_AUDIT dari screenshot uiux/ (skor per kategori).
  → SELESAI: `qa/VISUAL_AUDIT.md`, 11 halaman, rubrik 6 kategori.
- [x] Uji matrix peran × sidebar gating (9 peran, bukan hanya admin).
  → SELESAI: `qa/PERMISSION_MATRIX.md`, admin + 8 peran × 26 rute, semua cocok.
- [x] Alur komparasi akta + sisip klausul klik-penuh.
  → SELESAI: langkah 9a/9/10 di `interactions.py` (klausul → revisi → hash → komparasi).

P1 (pengalaman):
- [x] Badge angka sidebar: kini hanya Permohonan; tambah tugas terbuka bila relevan. → SELESAI v0.5.14.
- [x] Tab client_detail: ingat tab aktif setelah submit. → SELESAI v0.5.15 (sessionStorage).
- [x] Grafik: tooltip titik sudah ada (title); tambah label nilai bila diminta. → DIPUTUSKAN CUKUP v0.5.16: tooltip + sumbu bulan + legenda memadai; label angka di tiap titik membuat grafik sesak di mobile.
- [x] Waarmeking terpisah, Dokumen Masuk/Keluar, Estimasi, Laporan khusus. → DIPUTUSKAN CUKUP v0.5.16: kebutuhan terpenuhi modul kini (peringatan=notifikasi+SLA+retensi, arsip=arsip fisik+DMS classification, estimasi=kalkulator+quotation, laporan=/reports+/metrics+/audit/export).
- [x] Duplikat P1 (grafik, tab klien, waarmeking) → DITUTUP sebagai sudah selesai/diputuskan di atas.

P2 (polish):
- [x] Avatar foto profil (kini inisial); upload + crop bila diminta. → SELESAI v0.5.18: upload raster ≤10MB + auto-crop persegi tengah + re-encode (migrasi 035, serve privat /avatar, tampil di topbar + /settings, TestSquareCropPNG hijau). Crop manual interaktif tidak dibuat (cukup auto-crop).
- [x] Mode ringkas sidebar (collapse) — kini drawer responsif saja. → SELESAI v0.5.16: tombol "⫷ Ringkas" sembunyikan sidebar + tombol ☰ floating untuk membuka; preferensi tersimpan di localStorage per browser.
- [x] Audit pembaca layar + keyboard penuh. → SELESAI (batas jujur): `qa/ACCESSIBILITY_AUDIT.md`, 14/14 halaman lolos audit DOM + keyboard via `scripts/qa_shots/a11y.py`. Perbaikan nyata: skip link di `/docs` dan `/layanan`, nama kontrol pada filter/select unggahan, hierarki heading, dan footer. Sesi NVDA/JAWS sungguhan tetap tidak diklaim.

BLOCKED:
- Screenshot lab perangkat fisik (hanya Chromium headless tersedia).
