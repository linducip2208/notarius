# PERFORMANCE BASELINE — STAGE 2

Tujuan: punya angka acuan yang bisa dibandingkan setelah perubahan, bukan
klaim "cepat". Angka diambil dari instance lokal dengan data uji, bukan
produksi.

## Metode

- Script: `scripts/e2e/perf_probe.js`
- 20 permintaan berurutan per rute dengan sesi login yang sudah panas
  (login tidak dihitung).
- Yang diukur: waktu server + transfer dari `fetch` Node, termasuk render
  template dan query MySQL.
- Host: Windows, Go 1.26.11, MySQL 8.4 lokal, Chrome tidak terlibat.
- Data: database `notaryos_e2e` (8 klien, 7 permohonan, 7 akta, 7 invoice,
  6 berkas, 6 halaman CMS).

## Hasil (ms)

| Rute | Status | Ukuran | p50 | p95 | max |
|---|---|---:|---:|---:|---:|
| `/app` | 200 | 55,5 KB | 34,5 | 62,7 | 62,7 |
| `/clients` | 200 | 42,4 KB | 16,7 | 40,6 | 40,6 |
| `/requests` | 200 | 52,5 KB | 10,0 | 16,3 | 16,3 |
| `/deeds` | 200 | 45,9 KB | 9,3 | 18,8 | 18,8 |
| `/finance` | 200 | 47,3 KB | 13,1 | 36,4 | 36,4 |
| `/dms/library` | 200 | 41,2 KB | 7,4 | 17,6 | 17,6 |
| `/tasks` | 200 | 34,4 KB | 9,8 | 32,4 | 32,4 |
| `/audit` | 200 | 52,6 KB | 13,0 | 29,4 | 29,4 |

Observasi:

- Dashboard adalah rute terberat (beberapa query agregat + grafik). p95
  62,7 ms masih jauh di bawah anggaran 300 ms untuk halaman server-rendered.
- `/finance` sebelumnya melakukan satu query per invoice untuk menentukan
  badge DP/PELUNASAN. Sekarang satu query batch; biaya tidak lagi tumbuh
  linear terhadap jumlah invoice pada halaman.
- Halaman daftar memakai `LIMIT` dan indeks `office_id`; tidak ada full scan
  yang terlihat pada dataset uji.

## Cara mengulang

```bash
export BASE_URL=http://127.0.0.1:18080
export E2E_EMAIL=... E2E_PASS=...
export PERF_N=20
node scripts/e2e/perf_probe.js
```

Naikkan `PERF_N` (mis. 100) untuk p95 yang lebih stabil. Untuk perbandingan
produksi, jalankan probe dari host yang sama terhadap instance staging agar
selisihnya bermakna.

## Batasan

- Dataset kecil; ini baseline latensi kode, bukan uji beban.
- Belum ada uji konkuren HTTP (mis. 50 request paralel) maupun `pprof`.
  Concurrency correctness sudah diuji terpisah di `tests/concurrency_stage2_test.go`.
- Angka host pengembangan Windows tidak boleh dikutip sebagai kapasitas
  produksi VPS.
