# SECURITY AUDIT — NOTARYOS (2026-11-29)

## Kontrol yang terverifikasi ada

| Kontrol | Bukti kode/tes |
|---|---|
| Password hashing | bcrypt cost 12, `internal/auth/auth.go` |
| Session server-side | tabel `sessions`, cookie HttpOnly/SameSite/Secure |
| Revalidasi sesi | role + `is_active` dibaca ulang tiap request (`auth.SQLStore.Get`) |
| CSRF | double-submit cookie, middleware `middleware/csrf.go` |
| Rate limit | login/setup/upload/OCR/verify, sweep memori |
| Lockout | 5 gagal per email+IP, 20 gagal per email / 15 menit |
| RBAC | `internal/rbac`, dicek di handler; UI hanya presentasi |
| Tenant isolation | `office_id` dari sesi pada query dan store |
| Audit | hash chain HMAC, UI read-only |
| NIK | AES-256-GCM (`cryptoxx`), hanya last4 untuk tampilan |
| MFA | TOTP, step-up 5 menit, re-auth saat enroll; seed dienkripsi AES-GCM |
| Upload | allowlist MIME, magic-byte sniff, batas 100 MB, SHA-256 |
| SVG CMS | validasi seluruh dokumen + CSP sandbox |
| Path traversal | `storage.LocalStore.path` + ref acak |
| Header | nosniff, frame, referrer, permissions, HSTS, CSP |
| SQL | seluruh input lewat placeholder; sort/kolom dari whitelist |

## Temuan yang diperbaiki pada audit ini

1. **Eskalasi peran** — office_admin dapat membuat super_admin/notary.
   Diperbaiki dengan `creatableRoles`; diuji lewat HTTP (`TestUserCreateRejects...`).
2. **Mutasi DMS oleh auditor/finance** — metadata, versi, workflow, checklist,
   relasi, field, restore. Diperbaiki dengan permission `doc.manage` +
   `requireDocManage`; diuji lewat HTTP (`TestDMSMetaMutationRequiresDocManage`).
3. **Bulk approve melewati approval chain** — diperbaiki (`PermApproveDeed` +
   `chainSatisfied`).
4. **Cross-tenant referensi** — invoice/permohonan/draf/janji bisa menunjuk
   entitas kantor lain. Diperbaiki di store + tes integrasi.
5. **Portal link lintas kantor / banyak link** — diperbaiki cek office/role +
   `ReplaceClientLink` atomik.
6. **Audit lintas kantor** — query `/audit`, dashboard, export kini scope
   `office_id`.
7. **SVG stored XSS** — validasi penuh + CSP.
8. **Sesi tidak mengikuti perubahan role/deaktivasi** — join users/roles.
9. **XFF spoofing + memory leak rate limiter** — diperbaiki dan diuji.
10. **Login enumeration** — pesan generik + bcrypt dummy.
11. **Read-only auditor bisa membuat protokol** — diperbaiki.
12. **Content-Disposition injection** — `mime.FormatMediaType`.
13. **Setup race** — `GET_LOCK`.
14. **Versi akta race** — row lock dalam transaksi.

## Residual risk (belum ditutup)

- CSP sudah nonce/strict; `script-src-attr 'none'`. (Stage 2)
- Token sesi baru disimpan sebagai SHA-256 digest. (Stage 2)
- Race detector sudah PASS di WSL Linux; CI remote belum dieksekusi.
- Belum ada penetrasi independen/DAST komersial.
- Login CSRF (`POST /login` dikecualikan dari CSRF) tetap mungkin secara teori.
- Push subscription menerima endpoint https apa pun; belum ada sender sehingga
  SSRF belum dapat dieksploitasi, tetapi harus divalidasi ulang jika sender
  ditambahkan.
- Kebijakan retensi/legal belum divalidasi notaris.

## Rekomendasi sebelum produksi

1. Jalankan `go test -race ./...` di CI Linux.
2. Pen-test eksternal minimal pada auth, DMS share, portal, upload.
3. Aktifkan TLS + `FORCE_HTTPS=true` + `COOKIE_SECURE=true`.
4. Pertimbangkan hash token sesi (SHA-256) saat ada jendela maintenance.
5. Review notaris atas alur akta/wasiat/retensi (bukan klaim otomatis).
