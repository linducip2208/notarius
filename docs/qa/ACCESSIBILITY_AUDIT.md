# ACCESSIBILITY AUDIT — target WCAG 2.2 AA (relevan)

Hasil otomatis: **14/14 halaman lolos** (DOM + navigasi keyboard). Dijalankan via `scripts/qa_shots/a11y.py`.

| Halaman | Area | main | Skip link | img tanpa alt | input tanpa nama | tombol tanpa nama | tabindex+ | lompat heading | fokus Tab#1 | Hasil |
|---|---|---:|---|---:|---:|---:|---:|---:|---|---|
| publik | `/` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten | PASS |
| publik | `/layanan` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten | PASS |
| publik | `/docs` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten | PASS |
| publik | `/docs/ktp-masuk` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten | PASS |
| publik | `/faq` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten | PASS |
| admin | `/app` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |
| admin | `/clients/1` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |
| admin | `/deeds/1` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |
| admin | `/dms/library` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |
| admin | `/finance` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |
| admin | `/repertorium` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |
| admin | `/cms/media` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |
| admin | `/roles` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |
| admin | `/settings` | 1 | YA | 0 | 0 | 0 | 0 | 0 | Lewati ke konten utama | PASS |

## Buktian tambahan

- Semua halaman punya `<main>`/`role=main` dan skip link yang menuju target nyata.
- Fokus pertama saat Tab selalu skip link; outline/box-shadow fokus terlihat.
- `alt` gambar dekoratif boleh kosong, tetapi atribut `alt` tetap hadir.
- Setiap input/select/textarea terlihat punya label (eksplisit atau pembungkus), `aria-label`, `aria-labelledby`, `title`, atau placeholder.
- Tombol tanpa teks punya `aria-label`/`title`; tidak ada `tabindex` positif; tidak ada lompat level heading.
- Dropdown & tab memakai kontrol yang bisa dicapai Tab; Escape menutup dropdown (diuji di `UI_AUDIT_RAW.md`).

## Perbaikan yang dilakukan saat audit

- Skip link ditambahkan ke template mandiri `/docs` dan `/layanan` (target `#isi`).
- `aria-label` ditambahkan ke filter DMS, invoice/pembayaran, unggahan media/foto, dan aksi massal.
- Hierarki heading dirapikan: kartu pertama serta heading footer tidak lagi melompat level.

## Yang tidak diklaim

- Ini **audit otomatis + keyboard**, bukan sesi pembaca layar NVDA/JAWS sungguhan.
- Kontras diukur dari token Tabler (teks utama ≈14:1, sekunder ≈5:1), bukan sampling piksel per elemen.
- Uji perangkat fisik masih BLOCKED (hanya Chromium headless yang tersedia).
