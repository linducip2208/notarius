# INTERACTION TESTS — skenario klik (browser)

Dijalankan: `QA_BASE=http://127.0.0.1:8081 python scripts/qa_shots/interactions.py`
(2026-11-27, Chromium headless Playwright, server uji terpisah dari :8080).

| # | Skenario | Langkah | Harapan | Hasil |
|---|---|---|---|---|
| 1 | Login valid | isi email+sandi → Masuk | redirect /app + sapaan nama | PASS |
| 2 | Login salah | sandi salah | error, tetap di /login | PASS |
| 3 | Sidebar aktif | buka tiap menu | item menyala emas | PASS |
| 4 | Quick create | + Buat → tiap item | form tujuan terbuka | PASS |
| 5 | Notif dropdown | buka → tandai dibaca | badge hilang | PASS |
| 6 | Client tab | klik 8 tab (info/id/doc/svc/fin/comms/act/set) | panel berganti | PASS 8/8 |
| 7 | Client filter+sort+page | ubah tiap kontrol | URL + hasil konsisten | PASS |
| 8 | Ekspor CSV | klik | file terunduh (`klien.csv`, 1946 b) | PASS |
| 9 | Deed: template+klausul | seed klausul, sisip klausul, simpan revisi | isi berubah 0→49 char, versi +1, hash berubah | PASS |
| 10 | Deed komparasi | klik Bandingkan | dua kolom tampil (v2) | PASS |
| 11 | Repertorium filter+cetak | filter + print | hasil + dialog cetak | PASS |
| 12 | Logout | Keluar | sesi mati, /login | PASS |
| 13 | Landmark a11y | periksa `<main>`/skip link | hadir | PASS |

Status: **15/15 PASS (2026-11-27)** — `interactions.py`, termasuk 9a (sisip klausul
mengubah isi) dan 12 (logout lewat dropdown profil). Skrip memakai `QA_BASE`
(default `http://127.0.0.1:8080`) sehingga bisa dijalankan di server uji tanpa
mengganggu server produksi/lokal yang sudah berjalan.
