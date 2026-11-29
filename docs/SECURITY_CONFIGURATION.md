# SECURITY CONFIGURATION — NOTARYOS

## Wajib produksi

| Variabel | Nilai | Catatan |
|---|---|---|
| `FORCE_HTTPS` | `true` | redirect non-TLS (health dikecualikan) |
| `COOKIE_SECURE` | `true` | cookie sesi/CSRF hanya HTTPS |
| `TRUSTED_PROXIES` | IP/CIDR nginx/LB | XFF/XFP hanya dari sini |
| `DB_HOST` | `127.0.0.1`/private | MySQL tidak publik |
| `DB_PASS` | acak kuat | env 0600 |
| `NOTARYOS_FIELD_KEY` | base64 32 byte | NIK + MFA TOTP seed + segel/QR + HMAC MFA |
| `NOTARYOS_CHAIN_KEY` | acak | audit chain; backup terpisah |
| `STORAGE_DIR` | path privat | 0750 dir, 0640 file |
| `APP_BASE_URL` | `https://domain` | QR verifikasi |
| `READ_ONLY` | `false` normal | `1` mode darurat |

## Cookie

- Nama: `SESSION_NAME` (default `notaryos_sess`).
- HttpOnly, SameSite=Lax, Secure sesuai config.
- Token sesi 256-bit crypto/rand; DB menyimpan SHA-256.
- CSRF: cookie terpisah `*_csrf`, token di form.

## CSP

```
default-src 'self';
style-src 'self' 'unsafe-inline';
script-src 'self' 'nonce-<per-response>';
script-src-attr 'none';
img-src 'self' data:;
font-src 'self' data:;
object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'
```

Semua handler UI memakai `data-confirm`/`data-action` di `data-actions.js`.
Jangan menambah `onclick` baru.

## Upload

- Hanya JPEG/PNG/WebP/PDF (DMS), CMS juga SVG tervalidasi.
- Magic-byte sniff; nama file tidak dipakai sebagai path.
- Maks 100 MB (DMS) / 10 MB (CMS).
- SVG aktif ditolak; response SVG diberi CSP sandbox.
- ClamAV opsional (`CLAMAV_ADDR`), fail-open dengan audit.

## Database

- User aplikasi hanya grant pada DB aplikasi.
- Backup user terpisah, read-only bila memungkinkan.
- `DB_TLS=true` bila koneksi melewati jaringan.
- Jangan pakai `root` untuk aplikasi.

## Logging

- slog JSON; tidak mencatat password, token, cookie, isi dokumen.
- Audit actor/action/entity; NIK dimask.
- Pastikan log rotation + akses terbatas.

## Toolchain

- Go **1.26.11** di `go.mod`.
- `govulncheck ./...` clean pada versi ini.
- CI Linux wajib menjalankan race detector.
