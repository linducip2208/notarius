# DEPLOYMENT — NOTARYOS

Dokumen ini merangkum deployment yang ada. Prosedur detail tetap di
`docs/DEPLOYMENT_GUIDE.md` dan artefak `deploy/`.

## Prasyarat

- Linux VPS (Ubuntu 24.04), MySQL 8, nginx, systemd.
- Go untuk build: `CGO_ENABLED=0 go build -trimpath -o bin/notaryos ./cmd/notaryos`.
- Domain/TLS (certbot) untuk produksi.
- `NOTARYOS_FIELD_KEY` base64 32 byte (wajib untuk NIK dan QR/verifikasi).
- Storage lokal writable atau kredensial S3-compatible.

## Langkah ringkas

1. Buat database + user dengan `deploy/mysql/init.sql` (ganti password).
2. Salin binary + `migrations/` + `web/` + `internal/app/templates/` (template
   di-embed, tetapi aset `web/` disajikan dari disk) ke `/opt/notaryos`.
3. Isi `/etc/notaryos/env` mode 0600 (lihat `.env.example`).
4. Jalankan binary; migrasi 001-039 diterapkan otomatis dan dicatat di
   `schema_migrations`.
5. Pasang `deploy/systemd/notaryos.service`, aktifkan.
6. Pasang nginx `deploy/nginx/notaryos.conf`, TLS, lalu set:
   - `FORCE_HTTPS=true`
   - `COOKIE_SECURE=true`
   - `TRUSTED_PROXIES=<IP nginx>`
7. Cek `/healthz` dan `/readyz`.
8. Atur backup DB (`deploy/backup/backup.sh`) + backup berkas
   (`backup_files.sh`), uji restore ke DB terpisah.
9. Timer pengingat: `deploy/systemd/notaryos-reminder.timer` +
   `run-reminder.sh` (akun layanan `office_admin`, tanpa MFA, env 0600).
10. Jangan seed data produksi palsu; buat admin lewat `/setup` sekali pakai.

## Perubahan audit yang memengaruhi deployment

- Migrasi baru **036-039** (permission `doc.manage`, indeks penugasan, hash token sesi, lock audit). Boot otomatis menerapkannya;
  untuk migrasi manual tambahkan ke target `make migrate` (sudah diperbarui).
- Tidak ada perubahan env wajib baru.
- Role `finance` dan `auditor` kini **tidak** dapat mengubah dokumen DMS;
  operasi dokumen harian memakai `staff`, `doc_operator`, `notary`,
  `substitute_notary`, `office_admin`, `super_admin`.

## Rollback

- Kode: deploy binary sebelumnya.
- Database: restore backup terverifikasi; Migrasi 036-039 hanya menambah baris
  permission/role_permissions (aman dibiarkan saat rollback kode lama).

## Checklist go-live

- [ ] TLS aktif, `FORCE_HTTPS=true`, `COOKIE_SECURE=true`.
- [ ] `/readyz` 200.
- [ ] Backup + restore drill berhasil.
- [ ] Admin pertama dibuat, MFA diaktifkan.
- [ ] Review notaris atas alur akta/wasiat/retensi.
- [ ] Uji satu permohonan end-to-end.
- [ ] Uji unggah/unduh dokumen dan tautan share.
- [ ] Uji invoice + pembayaran + kuitansi.
