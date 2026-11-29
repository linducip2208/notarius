# CSP HARDENING — STAGE 2

## Sebelum

```
script-src 'self' 'unsafe-inline'
```

Seluruh 26 inline `<script>` pada template dan JSON-LD bergantung pada
`unsafe-inline`.

## Implementasi

`internal/middleware/csp.go`:

- Menghasilkan nonce acak 18 byte per response (`crypto/rand`, base64url).
- Menetapkan:
  ```
  script-src 'self' 'nonce-<random>'
  script-src-attr 'none'
  object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'self'
  ```

Semua 47 atribut `onclick` telah dipindahkan ke `data-confirm`/`data-action`
dan ditangani oleh `/assets/notarius/data-actions.js`. `script-src-attr 'none'`
sekarang menolak handler inline.
- Membuffer response `text/html`, menyuntikkan `nonce` ke **setiap** elemen
  `<script>` (termasuk `src` lokal dan JSON-LD), lalu menulis body.
- Response non-HTML (PDF, ZIP, CSV, JSON, aset) langsung pass-through tanpa
  diubah.
- Cookie/header tetap ditulis sebelum body; Content-Length dihapus jika buffer
  HTML berubah.

`script-src` tidak lagi memakai `unsafe-inline`. Nonce berbeda per response.

## Bukti

- `TestCSPNonceInjectsAndRemovesUnsafeInlineScript`
- `TestCSPNonceLeavesNonHTMLUntouched`
- E2E Chrome: response `/app` memiliki `script-src ... 'nonce-...'` dan semua
  script same-origin memiliki nonce; tidak ada error console dari CSP aplikasi.

## Status

**COMPLETE untuk script element dan attribute handler.**

- 0 `onclick`/`onchange`/`onload` tersisa di template.
- Confirm/print/tab/reload/clause/sidebar ditangani delegated listener.
- `script-src-attr 'none'`.
- Script `data-actions.js` juga dimuat pada halaman publik dan offline, serta
  di-precache service worker.

Residual: HTML injection melalui konten CMS tetap harus dicegah oleh sanitizer
(already allowlist), bukan oleh CSP saja.
