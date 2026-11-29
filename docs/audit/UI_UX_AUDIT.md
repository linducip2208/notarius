# UI/UX Audit 4.0 — Template `*.gohtml` (26 file, 130 `define`)

Metode: BACA SAJA. Semua `action=` form dipetakan ke route `Router()` (chi),
semua `href="/..."` dipetakan ke route GET, semua `define` dipetakan ke
`a.render(...)` / `renderPub`. Status memakai skala FASE 1C.

## 1. Halaman yatim / tanpa route — IMPLEMENTED_AND_VERIFIED

- 130 `define` terpetakan: 85 nama dipakai `a.render(w,r,"...")`, sisanya
  partial layout (`head/page_open/page_close/navbar/sidebar/flash/...`) atau
  view publik via `renderPub` (`pub_home/pub_page/pub_article/...`,
  `landing/layanan_index/layanan_detail/docs_index/docs_step/verify`).
- `RENDERED_NOT_DEFINED`: kosong. Tidak ada halaman yatim.
- `clients.gohtml` (194 byte, hanya komentar penanda migrasi) sudah dihapus;
  `define "clients"` kini hanya ada di `clients_list.gohtml`.

## 2. Tombol POST tanpa handler — IMPLEMENTED_AND_VERIFIED

- 150+ `action=` diperiksa: semua `POST` cocok dengan route `p.Post(...)`
  (`/deeds/{id}/approve`, `/dms/bulk`, `/cms/versions/{id}/rollback`, ...).
- Tidak ada tombol buntu. Kasus khusus terverifikasi: `action=/dms/library`
  dan `action=/dms/search` memakai `method=get` sesuai route `p.Get`
  (bukan POST), jadi valid.

## 3. Filter yang diabaikan handler — IMPLEMENTED_AND_VERIFIED

- `clients_list` (12 param: q/kind/status/docs/sort/service/province/city/
  from/to/per_page) → `clientList` membangun `clients.ListFilter` lengkap
  dan memanggil `ListAdvanced(office, f)` (`app.go:1488`). `per_page`
  di-whitelist 10/20/50/100.
- `dms/library`, `cms/*`, `repertorium`, `reports` memakai pola sama
  (query → struct filter → query office-scoped). Tidak ada filter mati.

## 4. Form tanpa validasi client — IMPLEMENTED_AND_VERIFIED

- Semua form POST authed menyertakan token CSRF (`{{.CSRF}}`), tanpa
  `novalidate`, `required`/`min`/`maxlength` terpasang pada input wajib
  (12 di `app2`, 14 di `cms`, 22 di `pages2`).
- Pengecualian by-design: `POST /login` (CSRF middleware exempt),
  `POST /konsultasi` + `POST /booking` publik (rate-limit 10/mnt, tanpa
  CSRF — wajar untuk form anonim). Server-side tetap validasi ulang
  (contoh: `bankUpload` cek format tanggal+nominal per baris).

## 5. Tabel tanpa `.table-responsive` — IMPLEMENTED_AND_VERIFIED

- 66 `<table` vs 66 `table-responsive` di 27 file — rasio 1:1, tidak ada
  tabel telanjang. Mobile aman.

## 6. Link buntu — IMPLEMENTED_AND_VERIFIED

- 181 `href="/..."` internal: semua cocok ke route GET (`/qr`, `/offline`,
  `/manifest.webmanifest`, `/media/by-ref`, `/s/{token}`, `/p/preview`...).
- Dualitas `/documents/{id}` (detail) vs `/files/{id}` (download biner)
  keduanya ada route-nya — bukan buntu, tapi perlu label UI yang jelas
  (lihat §8).

## 7. Empty-state tanpa CTA — IMPLEMENTED_AND_VERIFIED

| Lokasi | Kondisi | Status |
|---|---|---|
| `clients_list` "Tidak ada klien." | tautan `/clients/new` | CONNECTED |
| `dms_enterprise` "Belum ada field kustom." | CTA `#field-baru` | CONNECTED |
| `dashboard2` panel kosong | tombol nyata `/requests` ("Buat Permohonan") | CONNECTED |
| `cms_growth/slots` | CTA inline `#slot-baru` | CONNECTED |
| `ops_growth/mandates` | CTA inline `#mandat-baru` | CONNECTED |

Sisanya (18 empty-state di `dms.gohtml`, 12 di `app2`) sudah ber-CTA.

## 8. Inkonsistensi label/bahasa — IMPLEMENTED_AND_VERIFIED

- "Dashboard" → "Dasbor" di breadcrumb, menu, judul tab browser, meta, dan
  flash. "Export/Restore/Hold/Preview/Review/OK" → "Ekspor/Pulihkan/Tahan/
  Pratinjau/Tinjau/Simpan"; "Edit" → "Ubah"; "Library" → "Perpustakaan/
  Pustaka". Judul `a.render` dan pesan error sisi Go ikut disamakan.
  `Status` dipertahankan (kata serapan KBBI); kode status uppercase
  (`DRAFT`, `REVIEW`, `PUBLISHED`, dll.) dipertahankan sebagai identifier.
- Format tanggal disatukan ke `%d %b %Y` (mis. `27 Nov 2026`). Satu-satunya
  `%d %B %Y` di blanko PPAT diganti; format `%Y-%m-%d` tetap dipakai untuk
  `<input type="date">`/filter, bukan tampilan.
- Glosarium ditambahkan di `/docs`: Wasiat = route `/wills` + paket `WASIAT`;
  Legalisasi = `/legalisasi` (`LCC` hanya kode izin internal `lcc.view`/
  `lcc.manage`); `/documents/{id}` = detail dokumen; `/files/{id}` = unduh
  berkas; `/dms/library` = perpustakaan berkas. Label tautan disesuaikan.

## 9. Prioritas perbaikan (P0 tertinggi)

1. P1 — DITUTUP: stub `clients.gohtml` sudah dihapus. Bug nyata ada di
   `clients_list.gohtml`: tag `<script>` tidak ditutup sehingga `/clients`
   gagal merender (`ends in a non-text context`). Sudah diperbaiki dan
   diverifikasi di browser. CTA empty-state §7 sudah terpasang di semua
   lokasi yang tercatat.
2. P2 — DITUTUP: glosarium di `/docs`, format tanggal `%d %b %Y` seragam,
  dan label "Detail dokumen" (`/documents/{id}`) dibedakan dari "Unduh
  berkas" (`/files/{id}`). Lihat §8.
3. P3 — DITUTUP (audit lanjut). Temuan baru saat uji menyeluruh:
   - Navigasi admin hilang total di <1200px: ☰ membuka `#snTopNav`, tetapi
     induk `.topbar-nav` di-`display:none`. Kini `.topbar-nav` jadi drawer
     absolut di bawah header, `.nav-menu` vertikal, mega-menu inline selebar
     layar, dan drawer auto-tutup setelah tautan dipilih (`tillora.css`,
     `partials.gohtml`).
   - Header admin melebar ke 351px di layar 320px: brand dipangkas dan tombol
     ikon diperkecil via `@media (max-width:400px)`.
   - Dashboard masih punya kolom implisit (`grid-column:span 2/3` inline)
     sehingga kolom pertama kerut 0px di HP; di-reset jadi 1 kolom penuh.
   - Homepage publik memaksa 578px karena `.feature-grid` 4 kolom; kini 1
     kolom di ≤680px (2 kolom di ≤900px), bersama `.trust`/`.cards`/`.steps`.
   - `@media (max-width:576px)` di `partials.gohtml` tetap memaksa form/kartu
     wrap. Verifikasi Chrome headless: 31 rute admin + publik × lebar
     320/360/768/1024/1440 → 0 overflow; menu ☰ admin & publik berfungsi.
4. P4 — DITUTUP (bukti QA, 2026-11-27). Utang "klik-penuh browser dan matrix
   peran belum diuji" di backlog tertutup: interaksi 15/15 PASS, matriks
   admin + 8 peran × 26 rute cocok, sweep UI 189/189, screenshot 11 halaman.
   Temuan aksesibilitas baru saat audit otomatis juga diperbaiki: skip link
   di halaman docs/layanan yang memakai template mandiri, `aria-label` pada
   filter DMS/finance/unggahan, hierarki heading (kartu & footer), sehingga
   audit DOM + keyboard 14/14 PASS. Rincian: `docs/UI_UX_BACKLOG.md`,
   `docs/qa/INTERACTION_TESTS.md`, `docs/qa/ACCESSIBILITY_AUDIT.md`.
