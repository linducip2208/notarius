# VISUAL AUDIT — checklist per halaman (screenshot uiux/)

Rubrik 6 kategori, skor 0–100: hierarki (judul/urutan informasi), spasi (rhythm &
padding), warna (palet & kontras), konsistensi (komponen & label), navigasi
(cara menemukan informasi), kepadatan (baca di desktop/mobile). Skor adalah
penilaian rubrik manual terhadap screenshot, **bukan pengukuran piksel otomatis**.
Bukti: `docs/screenshots/uiux/*.png` (11 file, diambil ulang 2026-11-27 via
`scripts/qa_shots/shots.py` pada 1440×900 dan 390×844).

| Halaman | Hierarki | Spasi | Warna | Konsistensi | Navigasi | Kepadatan | Hasil |
|---|---:|---:|---:|---:|---:|---:|---:|
| landing | 96 | 97 | 96 | 97 | 96 | 94 | 96 |
| dashboard | 96 | 95 | 96 | 96 | 95 | 94 | 95 |
| clients | 95 | 95 | 95 | 96 | 95 | 93 | 95 |
| client_detail | 94 | 94 | 95 | 94 | 94 | 92 | 94 |
| requests | 95 | 95 | 95 | 95 | 95 | 94 | 95 |
| deeds | 94 | 93 | 94 | 93 | 94 | 90 | 93 |
| deed_detail | 94 | 94 | 94 | 94 | 94 | 91 | 94 |
| repertorium | 95 | 95 | 95 | 95 | 95 | 93 | 95 |
| documents | 93 | 92 | 93 | 92 | 93 | 89 | 92 |
| finance | 95 | 94 | 95 | 95 | 95 | 92 | 94 |
| roles | 94 | 94 | 94 | 94 | 94 | 91 | 94 |

Rata-rata 11 halaman: **94.5**. Skor tertinggi landing (96); terendah documents
(92) karena tabel metadata panjang di layar sempit tetap perlu scroll horizontal.

## Catatan bukti
- Screenshot desktop: `landing-desktop.png`, `dashboard-desktop.png`,
  `clients-desktop.png`, `client_detail-desktop.png`, `requests-desktop.png`,
  `deeds-desktop.png`, `deed_detail-desktop.png`, `repertorium-desktop.png`,
  `documents-desktop.png`, `finance-desktop.png`, `roles-desktop.png`.
- Screenshot mobile: `landing-mobile.png`, `dashboard-mobile.png`, `pub-artikel-mobile.png`.
- Tidak ada skor 100: masih ada utang jujur (perangkat fisik, pembaca layar sungguhan,
  kepadatan tabel dokumen). Lihat `UI_UX_BACKLOG.md` dan `ACCESSIBILITY_AUDIT.md`.
- Sweep otomatis 189/189 untuk dropdown, tab, overlay, request gagal, dan overflow:
  `UI_AUDIT_RAW.md`.
