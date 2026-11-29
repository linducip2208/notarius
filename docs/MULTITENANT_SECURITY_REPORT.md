# MULTI-TENANT SECURITY REPORT — STAGE 2

## Model tenant

Semua data operasional memiliki `office_id`. `officeOf(r)` berasal dari sesi
(atau acting cookie super_admin yang ditandatangani HMAC). ID objek bersifat
global, sehingga FK saja tidak cukup; setiap operasi harus memverifikasi
`office_id`.

## Automated proof

### Store-level (`tests/tenant_integrity_test.go`)
- Request tidak boleh memakai klien kantor lain.
- Invoice tidak boleh memakai klien/permohonan kantor lain.
- Draf akta tidak boleh tertaut permohonan kantor lain.
- Appointment tidak boleh memakai klien kantor lain.
- Assignment hanya staff aktif kantor sendiri.
- Client merge memindahkan seluruh tabel milik klien.
- Portal link menggantikan link lama, bukan menumpuk.

### HTTP-level (`tests/multitenant_http_test.go`)
Login sebagai notaris Office A, lalu mencoba objek Office B:

| Operasi | Hasil |
|---|---|
| `GET /clients/{B}` | 404 |
| `GET /requests/{B}` | 404 |
| `GET /deeds/{B}` | 404 |
| `GET /deeds/{B}/pdf` | 403 |
| `GET /files/{B}` | 404 |
| `GET /documents/{B}` | 404 |
| `GET /invoices/{B}/receipt` | 404 |
| `POST /requests/{B}/move` | 4xx, status B tetap SUBMITTED |
| `POST /deeds/{B}/approve` | 4xx, status B tetap IN_REVIEW |
| `POST /documents/{B}/meta` | 404, confidentiality tetap RESTRICTED |
| `GET /clients?q=Rahasia` | tidak memuat klien B |
| `GET /clients/export?q=Rahasia` | tidak memuat klien B |

### Role isolation
- `POST /users`: office_admin tidak bisa membuat super_admin/notary; staff tidak
  bisa membuat user.
- Auditor ditolak mutasi DMS/task/protocol.
- Finance ditolak `POST /documents/{id}/meta` (HTTP E2E 403).
- Portal client hanya melihat client yang tertaut; `LinkedClient` tunggal.

## Background worker

- Reminder scan dibungkus named lock `notaryos_reminders`; tidak ada tenant
  context yang berpindah karena query tetap memakai `office_id` per iterasi.
- Setiap office diproses dengan `oid` eksplisit; tidak ada global cache.

## Residual / belum diuji

- Uji browser untuk seluruh IDOR endpoint belum lengkap.
- Super-admin acting lintas kantor hanya mengizinkan target ENTERPRISE; diuji
  lewat kode, bukan E2E.
- Tidak ada uji dua instance nyata; lock diuji via koneksi MySQL terpisah.
