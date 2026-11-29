# DATABASE ERROR HANDLING AUDIT — STAGE 2

## Prinsip

Tidak semua error DB harus mematikan request. Notifikasi, metrik, dan cleanup
bersifat best-effort. Operasi **auth, uang, akta, nomor/repertorium, versi
dokumen, audit, tenant, dan workflow** harus gagal eksplisit atau berada dalam
transaksi yang utuh.

## Temuan kritis dan perbaikannya

| Lokasi | Sebelum | Dampak | Perbaikan |
|---|---|---|---|
| `internal/app/ext.go` `deedApprove` | `_, _ = db.Exec` update saksi | Approval bisa tersimpan tanpa saksi/pembacaan; error SQL hilang | Error + RowsAffected diperiksa; 500/404 eksplisit |
| `deedApprove` query `request_id` | error diabaikan | Gate workflow bisa terlewati saat DB error | `ErrNoRows` dibedakan dari error DB; 500 |
| `deedApprove` hash `content_hash` | error diabaikan | Isi bisa dianggap valid saat query gagal | 500; self-heal diperiksa |
| `deedApprove` nomor/segel | seal `_` | Approval tanpa segel bila key tidak ada | `verifyCode` wajib sukses sebelum approval |
| `deedSign` | INSERT signature lalu UPDATE status terpisah | Bisa ada signature tanpa status SIGNED, atau sebaliknya | Satu transaksi + `SELECT ... FOR UPDATE` |
| `deedSign` nama penandatangan | error diabaikan | Signature tanpa nama | 500 |
| `internal/deeds` `SaveVersion` | COUNT/insert error diabaikan | Versi bisa salah/duplikat | Semua query diperiksa, row lock |
| `internal/deeds` `Approve` | COUNT duplikat / MAX entry diabaikan | Nomor/repertorium bisa salah | Error dikembalikan; retry hanya duplicate-entry |
| `internal/finance/quotation.go` | update EXPIRED + commit diabaikan | Quote kedaluwarsa bisa tetap dikonversi / status tidak tersimpan | Error dan commit diperiksa |
| `internal/audit` | insert gagal hanya log | Audit kritis hilang diam-diam | `RecordStrict` untuk approval/sign; `Record` best-effort |
| Audit chain | tail-row lock bisa forked | Dua event memakai `prev_hash` sama | Lock singleton `audit_chain_lock` (migrasi 039) |
| Session | delete/revoke best-effort | Sesi stale bisa tertinggal | Create/Get/Revoke error path diperketat; cleanup terjadwal |
| Worker reminder | error diabaikan/tidak ada lock | Duplikasi antar-instance | Named lock `notaryos_reminders` + log error |

## Error yang sengaja best-effort

| Area | Alasan |
|---|---|
| `notify.Create` / notifikasi in-app | Tidak boleh menggagalkan transaksi bisnis yang sudah commit |
| Metrik/statistik dashboard | Data tampilan; gagal = angka nol, bukan data palsu |
| Cleanup sesi/login_attempts | Housekeeping idempoten |
| Audit non-kritis (`Record`) | Dicatat di log server; tidak memblokir UI |
| Task SLA otomatis | Fail-open; approval tidak boleh bergantung pada task |
| Media/pageview | Non-transaksional |

## Aturan baru

- Critical operation tidak boleh mengirim sukses sebelum commit/result check.
- Jangan menelan error `tx.Commit()`.
- `RowsAffected` wajib diperiksa pada update status/approval.
- Transaction selalu `defer Rollback()` dan `Commit` diperiksa.
- Error internal ke pengguna tidak menyertakan SQL/DSN/credential.
- Retry hanya untuk deadlock/duplicate key yang dikenal, tidak untuk semua error.

## Tes

- `TestApproveHundredConcurrentAttempts`
- `TestConcurrentPaymentsNeverOverpay`
- `TestConcurrentDMSVersionsUnique`
- `TestAuditChainConcurrentAndTamperDetection`
- `TestWillDeedExportIsNotaryOnly`
- `TestCrossTenantHTTPObjectAccessDenied`

## Sisa

- Beberapa query baca dashboard/CMS masih `_ =` dan hanya memengaruhi tampilan.
  Diklasifikasikan LOW; tidak mengubah data.
- `payment.create` kini memakai `RecordStrict` + idempotency key unik
  (`payments.idem_key`). Retry setelah respons 500 tidak membuat pembayaran
  kedua; test `TestPaymentIdempotencyKeyPreventsDoublePayment` PASS.
