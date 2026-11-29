# API DOCUMENTATION — NOTARYOS

NOTARYOS adalah aplikasi server-rendered. Sebagian besar endpoint menerima
`application/x-www-form-urlencoded` atau `multipart/form-data` dan membalas
redirect HTML (POST/Redirect/GET). Hanya beberapa endpoint mengembalikan
JSON/teks.

## Konvensi

- Autentikasi: cookie sesi `SESSION_NAME` (default `notaryos_sess`).
- CSRF: field/cookie `csrf`; wajib pada semua POST di grup terautentikasi
  (kecuali `/login`).
- Otorisasi: dicek di server per handler; role tidak cukup, permission spesifik
  dan `office_id` diverifikasi.
- Error: 400 validasi, 403 izin, 404 tidak ditemukan/scope kantor, 409 konflik
  status, 429 rate limit, 503 DB/ops.
- Respons sukses form: `303 See Other` ke halaman terkait dengan `?flash=`.

## Endpoint publik

| Method | Path | Keterangan |
|---|---|---|
| GET | `/healthz` | liveness teks `ok` |
| GET | `/readyz` | ping DB; 503 bila gagal |
| GET | `/login` | form login |
| POST | `/login` | buat sesi; rate-limited |
| GET | `/setup` | wizard pertama (hanya bila `users` kosong) |
| POST | `/setup` | buat kantor + super_admin; named lock |
| GET | `/verify?code=` | verifikasi HMAC kuitansi/akta |
| GET | `/s/{token}` | unduh tautan DMS (expiry/max download) |
| GET | `/media/{id}` | media publik CMS (tidak untuk file privat) |
| GET | `/robots.txt`, `/sitemap.xml`, `/llms.txt` | SEO publik |

## Endpoint terautentikasi (contoh utama)

| Method | Path | Permission |
|---|---|---|
| GET | `/app` | login |
| GET/POST | `/clients`, `/clients/{id}` | `client.view` / `client.create` / `client.edit` |
| POST | `/clients/merge` | `client.edit` |
| GET/POST | `/requests` | `client.view` / `client.create` |
| POST | `/requests/{id}/move` | `client.edit` + gate workflow |
| POST | `/requests/{id}/assign` | `client.edit` |
| GET/POST | `/deeds`, `/deeds/{id}` | `deed.draft` / `deed.edit` |
| POST | `/deeds/{id}/approve` | `deed.approve` |
| POST | `/deeds/{id}/sign` | `deed.approve` |
| POST | `/deeds/{id}/archive` | `deed.approve` |
| POST | `/deeds/{id}/handover` | `deed.approve` |
| GET | `/repertorium`, `/protocols`, `/legalisasi` | `repertorium.manage` / `protocol.view` / `legalization.process` |
| GET/POST | `/finance`, `/invoices`, `/payments` | `finance.view` / `finance.manage` |
| GET | `/reports`, `/metrics` | `reports.view` |
| GET/POST | `/documents/*`, `/dms/*` | `client.view` baca; `doc.manage` untuk mutasi |
| POST | `/documents/{id}/share` | `legalization.process` atau `users.manage` |
| GET | `/audit`, `/audit/export` | `audit.view` |
| POST | `/settings/password` | login; revokes all sessions |
| POST | `/logout/all` | login; revokes all sessions |
| POST | `/users` | `users.manage` + role yang boleh dibuat |
| POST | `/offices/{id}/plan` | super_admin |
| GET | `/portal`, `/portal/invoices` | client (hanya data tertaut) |
| POST | `/portal/pay` | client + invoice miliknya |
| POST | `/push/subscribe`, `/push/unsubscribe` | login |
| POST | `/push/test` | `users.manage` (mengembalikan JSON) |

Daftar route lengkap ada di `internal/app/app.go` fungsi `Router()`.

## Perubahan kontrak pada audit ini

- `POST /requests/{id}/assign` **baru**: form `assignee_id` (kosong = lepas).
- `POST /users`: role di luar daftar yang diizinkan aktor → 403.
- `POST /users/{id}/link`: hanya akun `client` kantor yang sama; mengganti link.
- Mutasi DMS (`/documents/{id}/meta|version|workflow|link|fields|restore`,
  `/requests/{id}/checklist`, `/files/{id}/ocr`) kini membutuhkan `doc.manage`;
  finance/auditor mendapat 403.
- `POST /dms/bulk` action `approve` butuh `deed.approve` + approval chain.
- `/roles` untuk non-super_admin hanya menampilkan pengguna kantornya.
- `/audit` dan export dibatasi `office_id`.

Tidak ada perubahan format respons JSON yang sudah ada.
