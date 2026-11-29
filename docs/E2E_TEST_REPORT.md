# BROWSER E2E REPORT — STAGE 2

## Tooling

- `playwright-core` 1.65.1
- Google Chrome lokal (channel executable)
- Instance uji: binary NOTARYOS pada `127.0.0.1:18080`, database
  `notaryos_e2e` (terpisah), storage temp, `NOTARYOS_FIELD_KEY` uji.
- Tidak ada database produksi yang disentuh.

## Skenario inti

| Skenario | Hasil |
|---|---|
| Login salah ditolak, tidak masuk `/app` | PASS |
| Login benar → dashboard | PASS |
| Client wizard 3 langkah (identitas → kontak → konfirmasi) | PASS |
| Klien muncul di detail & pencarian | PASS |
| Upload PNG multipart nyata | PASS |
| Buat permohonan dari klien baru | PASS |
| Mobile 390×844 dashboard | PASS |
| CSP response punya nonce; `script-src` tanpa `unsafe-inline` | PASS |
| Semua script same-origin punya nonce | PASS |
| Finance `/finance` 200 | PASS |
| Finance `/offices` 403 | PASS |
| Finance `POST /documents/{id}/meta` 403 | PASS |
| Invoice dibuat lewat form `/invoices` | PASS |
| Pembayaran tepat melunasi invoice → status PAID | PASS |
| Kuitansi + QR receipt terbuka | PASS |
| CMS create page → PUBLISHED → render publik | PASS |
| Konten CMS `<script>` tersanitasi | PASS |
| Deed draft → simpan isi → review → approve saksi/nomor → sign → archive | PASS |
| DMS aksi massal (2 berkas → Verifikasi) | PASS |
| DMS unggah versi baru (v2) | PASS |
| DMS pulihkan versi lama sebagai versi baru (v3) | PASS |
| Portal client: hanya melihat permohonan miliknya | PASS |
| Portal client: `/requests/{lain}` 403, `/clients/{lain}` 403 | PASS |
| Portal client: `/finance` 403 | PASS |

## Crawl seluruh halaman admin

`scripts/e2e/crawl_smoke.js` melakukan BFS dari `/app` mengikuti semua tautan
same-origin (maksimum 220), lalu membuka tiap halaman.

| Metrik | Hasil |
|---|---|
| Halaman dikunjungi | **188** |
| HTTP 200 | **188** |
| HTTP 5xx | **0** |
| HTTP 4xx (dokumen/aset) | **0** |
| Console error aplikasi | **0** |
| Page error (uncaught JS) | **0** |

Halaman yang tercakup termasuk: dashboard, klien, permohonan, akta, keuangan,
DMS (library, chain, checklist, retensi, duplikat, field, OCR, arsip), CMS
(19 subhalaman), tasks, appointments, templates, tarif, expenses, audit,
repertorium, laporan, pengaturan, MFA, dan semua halaman publik.

## Bukti keluaran

```json
// stage2_smoke.js
{ "clientURL": ".../clients/8?flash=Klien+berhasil+dibuat",
  "requestURL": ".../requests/7?flash=Permohonan+dibuat...",
  "fileID": "6", "metaStatus": 403, "cspNonce": true,
  "errors": [], "http5xx": [] }

// finance_smoke.js
{ "invoice": "INV-E2E-...", "paid": true, "errors": [], "http5xx": [] }

// cms_smoke.js
{ "publicStatus": 200, "errors": [], "http5xx": [] }

// deed_smoke.js
{ "approved": true, "signed": true, "archived": true,
  "errors": [], "http5xx": [] }

// portal_smoke.js
{ "ownRequests": ["1795962507163"], "isolation": [403, 403],
  "staffArea": 403, "errors": [], "http5xx": [] }

// dms_smoke.js
{ "bulkVerified": true, "newVersion": true, "restoredVersion": true,
  "versionRows": 2, "errors": [], "http5xx": [] }

// crawl_smoke.js
{ "pages": 188, "byStatus": { "200": 188 }, "errors": [],
  "bad": [], "warn4xx": [] }
```

## Screenshot

- `docs/screenshots/e2e/dashboard-mobile.png`
- `docs/screenshots/e2e/request-detail.png`
- `docs/screenshots/e2e/receipt.png`
- `docs/screenshots/e2e/cms-public.png`
- `docs/screenshots/e2e/deed-archived.png`
- `docs/screenshots/e2e/dms-versions.png`
- `docs/screenshots/e2e/portal.png`
- `docs/screenshots/e2e/crawl-last.png`

## Script

`scripts/e2e/stage2_smoke.js`, `finance_smoke.js`, `cms_smoke.js`,
`deed_smoke.js`, `dms_smoke.js`, `portal_smoke.js`, `crawl_smoke.js`,
`perf_probe.js`.

## Latensi (probe lokal, 20 sampel per rute)

Lihat `docs/PERFORMANCE_BASELINE.md`. Ringkas: p95 semua rute terpanas
**≤ 63 ms** pada host pengembangan Windows dengan MySQL lokal.

## Tidak tercakup / NOT VERIFIED

- MFA challenge lewat browser (diuji lewat HTTP integration test).
- DMS approval chain lewat browser (diuji lewat HTTP integration test).
- Firefox/WebKit (hanya Chrome).
- Uji beban konkuren multi-instance di VPS (concurrency diuji di level Go).
- Aksesibilitas menyeluruh (hanya audit terarah).

## Catatan lingkungan

Chrome pada host ini memiliki proxy/extension Kaspersky yang menyuntikkan
header CSP kedua. Console error dari policy Kaspersky difilter; header CSP
aplikasi sendiri diverifikasi. Respons 4xx yang diharapkan (403 otorisasi)
juga difilter dari hitungan error, tetapi statusnya tetap di-assert eksplisit
oleh tiap skenario.
