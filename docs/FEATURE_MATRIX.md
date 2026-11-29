# FEATURE MATRIX — NOTARYOS (hasil audit kode 2026-11-29)

Legenda:
- **T** = terimplementasi dan teruji otomatis.
- **I** = terimplementasi, belum diuji end-to-end penuh.
- **P** = parsial / butuh data atau konfigurasi eksternal.
- **B** = terblokir eksternal.
- **L** = butuh validasi legal/notaris.

| Kapabilitas | Status | Bukti / catatan |
|---|---|---|
| Login, logout, sesi DB, MFA TOTP | T | `internal/auth`, `internal/mfa`, tes auth |
| RBAC 9 peran + mirror DB | T | `internal/rbac`, tes unit + HTTP |
| Kantor, pengguna, peran | I | `/settings`, `/roles`; pembatasan peran baru diuji |
| Audit log + hash chain | T | `internal/audit`; UI read-only |
| Klien individu/korporat | T | `clients`, tes integrasi |
| Identitas + verifikasi manusia | T | `identities`, NIK AES-GCM |
| Duplikat + merge klien | T | `MergeClients` + tes relink lengkap |
| Perwakilan, catatan, spesimen | I | UI + store; sebagian belum E2E |
| Katalog layanan | T | `services` seed |
| Permohonan + transisi status | T | `requests`, tes workflow |
| Checklist berkas | T | DMS checklist + gate |
| Penugasan petugas + beban kerja | T | `requests.Assign`, `/requests/{id}/assign`, workload |
| Janji temu | T | `appointments` + tes isolasi |
| Workflow engine per layanan | T | `internal/workflow`, tes integrasi |
| Draf akta berversi | T | `deeds`, row lock, tes |
| Review → approve → nomor + repertorium | T | `Approve`, `TestApproveConcurrent` |
| Tanda tangan internal + hash | I | `deedSign`; bukan PSrE |
| Serah-terima akta | I | `deedHandover` |
| Repertorium + ekspor | T | `/repertorium`, CSV |
| Protokol | I | `/protocols`; auditor read-only diperbaiki |
| Legalisasi/waarmerking/salinan | I | register + advance |
| Wasiat (akses terbatas) | I | `/wills`; perlu review notaris (L) |
| Template approved + clause | I | `/templates` |
| PDF/DOCX akta | T | `internal/pdf`, `internal/docx` |
| OCR | P/B | adapter Tesseract; binary tidak ada di host audit |
| AHU/OSS asistensi manual | I | `internal/gov`; tanpa API resmi |
| Invoice + PPN + pembayaran | T | `internal/finance`, tes overpay/isolasi |
| Quotation → invoice | T | tes integrasi |
| Piutang, kas/bank, anggaran, biaya | I | UI + store |
| Kuitansi + QR verifikasi | T | `verify`, HMAC |
| DMS metadata/versi/workflow | T | `internal/dms`, tes + HTTP auth |
| Approval chain DMS | T | `doc_approvals`, bulk diperbaiki |
| Share link kedaluwarsa | I | `doc_shares`, tes DMS dasar |
| Retensi + legal hold | I | tabel + UI; kebijakan L |
| Portal klien | T | isolasi link + tes |
| CMS publik + media | T | `internal/cms`, tes sanitasi/upload |
| Branding white-label | I | DB + template |
| Laporan bulanan/operasional | I | `/reports`, query nyata |
| Dashboard operasional | I | `/app`, query nyata |
| Backup/restore/deploy | I | `deploy/`; restore VPS belum diuji |
| PPAT | I | warisan; **tidak dikembangkan** dalam audit ini |

## Yang tidak diklaim

- Tidak ada klaim kepatuhan UU/PPAT/TPPU tanpa review ahli.
- Tidak ada klaim OCR produksi tanpa Tesseract.
- Tidak ada klaim race-free sampai `-race` dijalankan di Linux.
- Tidak ada klaim frontend E2E penuh; tes yang ada adalah unit, integrasi
  MySQL, dan tes otorisasi HTTP terarah.
