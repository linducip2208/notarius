# DATABASE — NOTARYOS

## Engine dan konvensi

- MySQL 8.x, `utf8mb4`, InnoDB, waktu UTC (presentasi WIB di `internal/wib`).
- Migrasi berurutan `migrations/001..039`, dicatat di `schema_migrations`.
- Runner `internal/database` memecah file per `;`, mengabaikan komentar `--`,
  dan toleran terhadap DDL yang sudah ada (1060/1050/1061/1068/1091).
- Semua tabel domain memiliki `office_id` (kecuali katalog global seperti
  `services`, `roles`, `permissions`).

## Area skema

| Area | Tabel utama | Integritas kunci |
|---|---|---|
| Core | `offices`, `users`, `roles`, `permissions`, `role_permissions`, `sessions`, `audit_logs`, `login_attempts` | FK user→office/role, session→user, office audit |
| Klien | `clients`, `identities`, `client_representatives`, `client_notes`, `client_specimens`, `user_client_links` | FK client, NIK cipher + last4 |
| Permohonan | `service_requests`, `request_events`, `appointments`, `matter_parties`, `service_workflow_rules` | FK office/client/service, event cascade |
| Akta | `deed_drafts`, `deed_versions`, `deed_signatures`, `repertorium`, `protocols`, `legalizations`, `wills`, `doc_templates`, `clauses` | `uq_deed_number(office_id,number)`, `uq_repert(office_id,entry_no)`, versi unik |
| Keuangan | `invoices`, `invoice_lines`, `payments`, `quotations`, `expenses`, `budgets`, `bank_mutations` | nomor invoice unik per kantor, payment idempotency key |
| DMS | `files`, `doc_versions`, `doc_relations`, `doc_categories`, `doc_workflow_events`, `doc_approvals`, `doc_shares`, `doc_holds`, `retention_policies` | versi unik, share token unik/expiry |
| Korporat | `companies`, `shareholders`, `company_officers`, `beneficial_owners` | FK request/company |
| CMS | `website_pages`, `website_articles`, `website_media`, `website_nav_items`, `website_faqs`, `website_services`, `website_bookings`, `website_inquiries` | slug unik per kantor/locale |
| Workflow | `workflow_templates`, `workflow_steps`, `workflow_instances`, `workflow_step_records` | template unik office+service+version |
| PPAT (warisan) | `ppat_register` | **tidak dikembangkan dalam audit ini** |

## Aturan integritas penting

- **Nomor akta** diisi pengguna, tidak di-generate ulang. Duplikat ditolak
  `uq_deed_number`. `Approve` mengunci baris kantor (`SELECT ... FOR UPDATE`),
  lalu menghitung `entry_no = MAX+1` dan menulis repertorium dalam satu
  transaksi. Unique `uq_repert` + retry menjadi jaring pengaman.
- **Versi akta** disimpan append-only; `SaveVersion` kini mengunci baris draf
  untuk mencegah dua penulis memakai nomor versi sama.
- **Pembayaran** memakai transaksi + `FOR UPDATE` pada invoice dan menolak
  overpay. Isolasi kantor diuji di `tests/integration_payment_scope_test.go`.
- **Tenant check** tidak boleh hanya mengandalkan FK global. Store kini
  memverifikasi `office_id` pada:
  - `requests.Create` (klien + layanan),
  - `finance.CreateInvoice` (klien + permohonan),
  - `deeds.CreateDraft` (permohonan),
  - `requests.Schedule` (klien + permohonan).
- **Merge klien** memindahkan permohonan, berkas, identitas, janji, catatan,
  invoice, legalisasi, wasiat, perwakilan, spesimen, pihak matter, dan tautan
  portal; baris duplikat yang tidak bisa dipindah (unique constraint) dihapus
  hanya setelah pindah, bukan sebelum.
- **Audit** memakai hash chain `prev_hash` + `chain_hash`; UI hanya baca.
- **Kuota storage** dihitung dari `SUM(files.size_bytes)` per kantor.

## Migrasi baru pada audit ini

`036_doc_manage_permission.sql`
- Menambah permission `doc.manage` dan mencerminkannya ke `role_permissions`
  untuk super_admin, office_admin, notary, substitute_notary, staff, doc_operator.

`037_request_assignee_index.sql`
- Indeks `(office_id, assignee_id)` untuk filter "Tugas Saya" dan agregasi
  beban kerja.

`038_session_token_hash.sql`
- `sessions.token_hash CHAR(64)` + unique index. Sesi baru menyimpan digest;
  sesi lama dirotasi saat dipakai.

`039_audit_chain_lock.sql`
- Singleton `audit_chain_lock(id=1)` untuk serialisasi append hash-chain lintas
  request/instance.

## Verifikasi

Database uji kosong `notaryos_audit_test` dibuat ulang, lalu
`NOTARYOS_TEST_DSN=... go test ./tests -count=1` menjalankan seluruh migrasi:
`test db migrations applied: 39`, 47 tes integrasi PASS.

## Catatan operasional

- Backup DB: `deploy/backup/backup.sh`; backup berkas: `backup_files.sh`.
- Restore: `restore.sh` ke DB terpisah, verifikasi jumlah tabel dan
  `schema_migrations`, baru promote.
- Jangan menjalankan migrasi destruktif pada produksi; runner hanya aditif.
