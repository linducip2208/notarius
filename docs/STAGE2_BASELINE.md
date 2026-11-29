# STAGE 2 BASELINE — NOTARYOS

Tanggal: 2026-11-29
Branch: `main` (tidak ada commit/push; working tree memang sudah kotor sebelum
Stage 2 dan perubahan pengguna dipertahankan).

## 1. Repository map aktual

| Lapisan | Kondisi |
|---|---|
| Entrypoint | `cmd/notaryos/main.go` |
| HTTP | chi, 42 paket Go |
| Database | MySQL 8, migrasi `001..039` |
| Template | `internal/app/templates/*.gohtml` (Tabler/server-rendered) |
| Auth | bcrypt-12, sesi MySQL, TOTP, CSRF, rate limit |
| RBAC | 9 peran, permission granular, mirror DB |
| Domain | clients, requests, deeds, finance, dms, corp, gov, cms, workflow |
| Test | 47 integration test MySQL + unit test per paket |
| Deploy | systemd, nginx, backup/restore, Dockerfile |

## 2. Git baseline

Working tree kotor sudah ada sebelum Stage 2 (dokumen, screenshot, template,
CSS, beberapa file Go). Tidak dilakukan reset/stash/checkout paksa. Perubahan
Stage 2 ditambahkan di atas kondisi tersebut. `git log` terakhir:
`6fd385c systemd service production + installer OCR ...`.

## 3. Baseline build/test

| Perintah | Hasil |
|---|---|
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test ./...` | PASS |
| Integration MySQL (sebelum Stage 2) | 35 test PASS |
| Migrasi DB kosong | 37 / 38 diterapkan (sebelum 039) |
| `go test -race` Windows | TIDAK BISA — GCC tidak ada |

## 4. Revalidasi temuan Stage 1

| # | Temuan | Status Stage 2 |
|---|---|---|
| 1 | Privilege escalation `POST /users` | Tetap tertutup (`creatableRoles`, tes HTTP) |
| 2 | DMS mutation auditor/finance | Tetap tertutup (`doc.manage`, clearance per file) |
| 3 | Bulk DMS approval bypass | Tetap tertutup (`deed.approve` + chain) |
| 4 | Cross-office references | Tetap tertutup (store + HTTP tenant tests) |
| 5 | Cross-office `userLink` | Tetap tertutup |
| 6 | Portal multi-link | Tetap tertutup (`ReplaceClientLink`) |
| 7 | `/roles` leakage | Tetap tertutup (scope kantor) |
| 8 | SVG validation | Tetap tertutup (full document + CSP) |
| 9 | Session role/deactivation | Diperkuat: token rotation pada role change |
| 10 | XFF spoofing | Tetap tertutup (rightmost untrusted) |
| 11 | Rate limiter cleanup | Tetap tertutup + tes sweep |
| 12 | Audit scope | Tetap tertutup |
| 13 | Protocol read-only | Tetap tertutup |
| 14 | Request assignment | Tetap ada + tes concurrency |
| 15 | Client merge relink | Tetap lengkap |
| 16 | `SaveVersion` concurrency | Tetap `FOR UPDATE`; DMS version sudah lock |
| 17 | DMS approval chain | Diperbaiki `roleSatisfies` |

**Regresi ditemukan pada baseline Stage 2:** tidak ada regresi fungsional.
Namun audit baru menemukan:
- sesi masih plaintext di DB;
- audit chain dapat bercabang saat penulisan konkuren;
- beberapa error DB kritis diabaikan (formulir saksi akta, commit quotation);
- worker tidak punya lock antar-instance dan tidak bisa dihentikan;
- CSP masih `script-src 'unsafe-inline'`.

## 5. Pekerjaan Stage 2

1. Session token hashing + rotasi legacy + logout-all.
2. Audit chain lock + strict audit untuk approval/sign.
3. Perbaikan error DB kritis & transaksi tanda tangan.
4. Concurrency 100 approval, payment, DMS version, assignment, invoice.
5. CI Linux dengan race detector.
6. CSP nonce tanpa `script-src unsafe-inline`.
7. Browser E2E smoke (Playwright/Chrome).
8. HTTP tenant-isolation tests.
9. Worker lock + graceful shutdown.
10. Dokumentasi dan skor akhir.
