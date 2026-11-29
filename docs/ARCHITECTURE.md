# ARCHITECTURE — NOTARYOS

## Ringkasan

NOTARYOS adalah **modular monolith Go** untuk kantor notaris Indonesia:
satu binary HTTP, MySQL 8, template server-rendered (Tabler/Metronic-style),
HTMX/JS minimal, tanpa microservice dan tanpa SPA build step.

```
cmd/notaryos/main.go
  └─ config.Load()              env + .env convenience
  └─ database.Open()            pool 25/5, ping wajib
  └─ database.Migrate()         migrations/*.sql, schema_migrations
  └─ app.New()                  store, template, storage, worker, session
  └─ app.Router()               chi + middleware + seluruh route
```

## Paket inti

| Paket | Tanggung jawab |
|---|---|
| `internal/app` | handler HTTP, render, route, komposisi UI |
| `internal/auth` | bcrypt, token sesi, SQL session store |
| `internal/rbac` | role/permission, satu sumber kebenaran di kode |
| `internal/middleware` | session, CSRF, rate limit, security header, HTTPS |
| `internal/clients` | klien, identitas (NIK terenkripsi), CRM, merge |
| `internal/requests` | permohonan, transisi status, janji, penugasan |
| `internal/deeds` | draf, versi, approval + repertorium, wasiat, legalisasi |
| `internal/finance` | invoice, pembayaran, quotation, piutang |
| `internal/dms` | metadata, versi, workflow, approval chain, retensi, share |
| `internal/files` | validasi upload, SHA-256, OCR queue integration |
| `internal/storage` | abstraksi lokal/S3, path traversal guard |
| `internal/audit` | audit log + hash chain HMAC |
| `internal/cms` | website publik, media, sanitasi HTML, branding |
| `internal/workflow` | engine langkah, aturan gerbang, SLA |
| `internal/workers` | pool goroutine untuk pekerjaan non-blokir |

## Middleware order (aktual)

1. `SecurityHeaders` (nosniff, frame, referrer, permissions, HSTS, CSP).
2. `RequireHTTPS` bila `FORCE_HTTPS=true` (XFP hanya dipercaya dari proxy).
3. `LoadSession` (cookie → context; role dibaca ulang dari DB).
4. `readOnly` (mode darurat `READ_ONLY=1` menolak non-GET).
5. Rate limiter per endpoint sensitif.
6. Grup terautentikasi: `RequireAuth` + `CSRF`.
7. Handler melakukan cek RBAC/tenant sendiri (defense in depth).

## Prinsip yang dipertahankan

- Server-side authorization; menu tersembunyi bukan keamanan.
- Semua query data operasional memakai `office_id` dari sesi.
- Nomor akta milik pengguna; entry repertorium dialokasikan dengan lock baris
  kantor + unique key + retry aman.
- Audit log tidak dapat diubah dari UI; perubahan sensitif dicatat.
- Berkas privat tidak pernah disajikan langsung; handler mengotorisasi lalu
  stream dari storage.
- Tidak ada data demo yang dipalsukan sebagai produksi.

## Alur request HTTP

```
browser → chi router → middleware → handler
        → store (SQL) → MySQL
        → template.ExecuteTemplate → HTML
```
Endpoint push/metrics mengembalikan JSON/teks; mayoritas UI memakai form POST
dan redirect (PRG), bukan API JSON publik.

## Batasan arsitektur

- `internal/app/app.go` dan `ext.go` besar; kandidat pemecahan berikutnya
  (bukan blocker).
- Worker mengandalkan ticker proses tunggal; multi-instance perlu job lock
  untuk reminder (belum diperlukan untuk skala satu kantor).
- Tidak ada cache eksternal (Redis) — sengaja, beban kantor kecil.
