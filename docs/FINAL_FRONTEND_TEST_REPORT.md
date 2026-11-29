# FINAL_FRONTEND_TEST_REPORT — 2026-11-21

## Build & statik
- `go fmt ./...`: BERSIH. `go vet ./...`: BERSIH. `go build ./...`: BERSIH.
- Unit: wib, docx, money, rbac, middleware, auth, gov, requests, cryptoxx, mfa, docengine — PASS.
  validate: PASS via biner rename (AV host, B-04).

## HTTP (server lokal :8080, login admin@contoh.id)
- 29/29 rute → 200: `/`, `/app`, `/dashboard`(redirect), `/login`, `/clients`, `/clients/export`,
  `/requests`, `/deeds`, `/repertorium`, `/repertorium/export`, `/protocols`, `/legalisasi`,
  `/gov`, `/finance`, `/expenses`, `/tariffs`, `/templates`, `/reports`, `/audit`, `/office`,
  `/tasks`, `/documents`, `/search`, `/portal`, `/settings`, `/metrics`,
  vendor CSS/JS/htmx lokal, 3 PNG landing.
- Konten: dashboard memuat Agenda/Aktivitas 6 Bulan/Notifikasi/Menunggu/Piutang; `/` memuat
  landing baru (bukan dashboard lama).

## Check nyata
- Nol `cdn.jsdelivr|unpkg` di template (grep kosong). CSP tanpa host CDN.
- Sidebar gating: tamu → redirect login; admin melihat semua grup. Matriks 9 peran × 26 rute
  TERBUKTI (208 sel, `matrix.py` → `qa/PERMISSION_MATRIX.md`) — utang QA tertutup.
- Komparasi akta, sisip klausul, filter repertorium, ekspor CSV: alur klik penuh browser
  TERBUKTI 15/15 (`qa/INTERACTION_TESTS.md`, `interactions.py`) — utang QA tertutup.
- Aksesibilitas: audit DOM + keyboard 14/14 (`qa/ACCESSIBILITY_AUDIT.md`); sweep UI 189/189
  (`qa/UI_AUDIT_RAW.md`). Sesi NVDA/JAWS sungguhan masih tidak diklaim.
- Mobile 320–1440px: overflow 0 pada 31 rute (Chromium headless); uji perangkat fisik
  masih BELUM (hanya headless tersedia).
