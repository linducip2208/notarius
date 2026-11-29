# BACKUP & RESTORE RUNBOOK

## Prinsip

- Backup rutin **tidak pernah** diuji dengan restore ke produksi.
- Restore drill memakai database target terpisah (`notaryos_restore`) dan
  direktori berkas uji.
- Backup DB dan backup berkas adalah dua hal terpisah dan keduanya wajib.

## Backup DB

`deploy/backup/backup.sh`:

- mysqldump transaksional + routines;
- gzip + GPG (`GPG_RECIPIENT`);
- retensi sesuai kebijakan operator;
- kredensial dari env, tidak di argv/log.

Verifikasi:

```bash
ls -lh /var/backups/notaryos/*.sql.gz.gpg
gpg --list-packets FILE | head
```

## Backup berkas

Lokal: `deploy/backup/backup_files.sh` (rsync + verifikasi jumlah/ukuran +
retensi + symlink `latest`).
S3: aktifkan bucket versioning + lifecycle; mirror ke bucket backup.

## Restore drill (wajib berkala)

1. Stop aplikasi untuk target restore (bukan produksi).
2. Buat DB kosong `notaryos_restore` + grant user aplikasi.
3. `deploy/backup/restore.sh FILE notaryos_restore` (verifikasi tabel +
   schema_migrations).
4. Restore berkas ke direktori uji.
5. Jalankan aplikasi uji dengan `DB_NAME=notaryos_restore`,
   `STORAGE_DIR=<direktori uji>`, port berbeda.
6. Cek `/readyz`, login admin uji, buka 1 klien/akta/dokumen, bandingkan
   checksum satu berkas DB vs storage.
7. Catat RTO/RPO dan jumlah baris.
8. Hapus DB/direktori uji setelah laporan.

## Kriteria sukses

- Jumlah tabel dan `schema_migrations` sesuai backup.
- Tidak ada error FK saat query sampel.
- Checksum berkas contoh sama.
- Aplikasi uji bisa login dan membaca data.
- Tidak ada kredensial produksi dipakai di lingkungan uji.

## Status

- Prosedur ada di repo.
- **Drill lokal PASS (2026-11-29):** mysqldump `notaryos_e2e` → restore
  `notaryos_restore_test`; counts clients 7/7, requests 6/6, files 5/5,
  schema_migrations 39/39; checksum berkas contoh SHA-256 sama.
- **Encrypted drill PASS (2026-11-29):** dump → gzip → GPG (RSA test key) →
  decrypt → restore `notaryos_restore_enc_test`; counts clients 7/7,
  files 5/5, migrations 39/39. Key test dibuat di GNUPGHOME sementara dan
  dihapus setelah drill.
- Drill VPS produksi: **NOT VERIFIED** (infrastruktur tidak tersedia).
