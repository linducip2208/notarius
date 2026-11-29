# ARCHITECTURE REFACTOR — STAGE 2 DECISION

## Audit

- `internal/app/app.go` masih sangat besar (routing, render, dashboard, client,
  request, deed, finance, portal, register).
- `internal/app/ext.go` juga besar (auth MFA, identity, deed lifecycle,
  templates, tasks, search, tariff, office).
- Tidak ada god-object service yang memaksa perubahan arsitektur; store per
  domain sudah terpisah dan dipakai lewat dependency injection di `App`.

## Decision: **NO LARGE REFACTOR IN STAGE 2**

Alasan:

1. Working tree sudah berisi banyak perubahan pengguna; refactor besar akan
   menyulitkan review dan berisiko menimpa pekerjaan tersebut.
2. Semua route dan perilaku harus dipertahankan; belum ada E2E penuh untuk
   seluruh halaman.
3. Perubahan Stage 2 sudah menyentuh auth, DMS, deed, finance, middleware,
   worker, dan template. Menambah pemindahan ribuan baris meningkatkan risiko
   regresi tanpa manfaat langsung bagi correctness/security.
4. Target Stage 2 adalah hardening, concurrency, tenant isolation, dan
   reliability — bukan estetika kode.

## Rekomendasi bertahap (future)

1. Ekstrak route registration per domain dari `Router()` ke
   `routes_auth.go`, `routes_clients.go`, dst tanpa mengubah path/middleware.
2. Ekstrak dashboard query ke `internal/app/dashboard_view.go`.
3. Ekstrak deed lifecycle handler ke service yang menerima store + audit.
4. Tambah route regression test (method+path+permission) sebelum memindahkan.
5. Setelah setiap kelompok: gofmt, vet, unit, integration, HTTP auth, E2E smoke.

Tidak ada file yang dipindahkan pada Stage 2. Struktur route/middleware tidak
berubah; hanya middleware CSP dan route `/logout/all`, `/requests/{id}/assign`
yang ditambahkan.
