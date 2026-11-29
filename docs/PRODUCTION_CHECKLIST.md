# PRODUCTION CHECKLIST — NOTARYOS

Status per 2026-11-29. `[x]` = terverifikasi di repo/lokal; `[ ]` = belum
terverifikasi di infrastruktur produksi.

## Build & runtime

- [x] `go build ./...` PASS
- [x] `go vet ./...` PASS
- [x] `go test ./...` PASS
- [x] Integration MySQL 47/47 PASS
- [x] Migrasi DB kosong 001–039 PASS
- [x] `go test -race ./internal/...` PASS di WSL Linux
- [ ] GitHub Actions remote belum dieksekusi
- [x] `govulncheck` tanpa vulnerability (Go 1.26.11)
- [x] Graceful shutdown worker/server
- [x] Database pool dibatasi (25 open / 5 idle)

## Security

- [x] Server-side RBAC + office scope
- [x] CSRF untuk POST terautentikasi
- [x] Session token di DB sebagai SHA-256, bukan plaintext (sesi baru)
- [x] MFA TOTP seed terenkripsi AES-GCM
- [x] Legacy session rotation on use
- [x] Logout dan logout-all
- [x] Ganti password + revoke semua sesi
- [x] Session invalid setelah role change/deaktivasi
- [x] CSP `script-src` nonce, tanpa `unsafe-inline`
- [x] `script-src-attr 'none'`; 0 handler inline; delegated data-actions
- [x] Upload MIME/magic-byte/size; SVG aktif ditolak
- [x] Audit chain serialized + strict untuk approval/sign
- [x] `govulncheck` clean
- [ ] Pen-test independen
- [ ] TLS + HSTS end-to-end di VPS

## Database

- [x] FK/unique/index diverifikasi
- [x] Concurrency 100 approval / payment / DMS version / assignment
- [x] Audit concurrent chain
- [x] Migration from empty DB
- [x] Migration incremental (037→039 pada DB uji)
- [ ] Backup/restore VPS
- [ ] Kapasitas/query plan produksi

## Deployment

- [ ] `FORCE_HTTPS=true`, `COOKIE_SECURE=true` di produksi
- [ ] `TRUSTED_PROXIES` hanya IP nginx/LB
- [ ] MySQL tidak terbuka ke publik
- [ ] Storage permission minimal (0640 file, 0750 dir)
- [ ] Secret env 0600, tidak di repo
- [ ] Log tidak berisi credential/token
- [ ] Health check `/readyz` 200
- [ ] Backup DB terenkripsi + retensi
- [ ] Backup berkas + verifikasi checksum
- [x] Restore drill DB + berkas lokal (counts + SHA-256 PASS)
- [ ] Restore drill di VPS produksi
- [ ] systemd restart policy + graceful shutdown
- [ ] nginx timeout/body size sesuai upload

## Product/legal

- [ ] Review notaris alur akta/wasiat/retensi/legalisasi
- [ ] OCR Tesseract terpasang (jika dipakai)
- [ ] Kebijakan retensi disetujui
- [ ] UU PDP/consent ditinjau
- [ ] PPAT legacy tidak diperluas tanpa keputusan bisnis
