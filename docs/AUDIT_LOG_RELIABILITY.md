# AUDIT LOG RELIABILITY — STAGE 2

## Desain

- Tabel `audit_logs` menyimpan actor, action, entity, entity_id, detail,
  office_id, timestamps, `prev_hash`, `chain_hash`.
- `chain_hash = HMAC-SHA256(prev_hash + payload)`; key dari
  `NOTARYOS_CHAIN_KEY` atau fallback `NOTARYOS_FIELD_KEY`.
- `Verify()` menghitung ulang rantai; baris tanpa chain (legacy) dilewati,
  bukan dianggap terverifikasi.
- Stage 2 menambahkan `audit_chain_lock` (migrasi 039) sebagai titik serialisasi
  append lintas request/instance.

## Mengapa lock baru

Sebelumnya append mengunci baris terakhir. Pada tabel kosong atau saat dua
writer membaca tail yang sama, dua event dapat memakai `prev_hash` yang sama
(rantai bercabang). Uji 25 event konkuren membuktikan hanya 1 baris tersimpan
sebelum perbaikan. Setelah lock singleton: 25/25 baris, `Verify` PASS.

## Strict vs best-effort

- `RecordStrict` dipakai untuk `deed.approve`, `deed.sign`,
  `repertorium.insert`. Jika audit gagal, response 500 jujur; operasi bisnis
  tidak dilaporkan sukses seolah audit lengkap.
- `Record` tetap best-effort untuk event non-kritis dan dicatat ke log server.
- Tidak ada password/token/session secret di audit. Login hanya email/IP.

## Tes

- `TestAuditChainConcurrentAndTamperDetection`: 25 concurrent + tamper → Verify
  gagal.
- `TestAuditChainDetectsMissingRow`: delete row → chain putus.
- Tenant scope `/audit`/export/query hanya kantor sendiri (Stage 1 + query
  terbaru).

## Key management

- `NOTARYOS_CHAIN_KEY` harus acak dan disimpan di secret manager/env 0600.
- Backup key terpisah dari backup DB; tanpa key, verifikasi rantai tidak bisa.
- Rotasi key akan memutus verifikasi baris lama; dokumentasikan dan simpan key
  lama untuk verifikasi historis. Belum ada tool rotasi otomatis.

## Residual

- `Record` non-strict yang gagal hanya tercatat di log aplikasi; tidak ada
  dead-letter/outbox.
- Pembayaran: audit strict + idempotency key unik; retry tidak menggandakan
  pembayaran. Duplicate audit pada retry dimungkinkan dan bukan korupsi data.
