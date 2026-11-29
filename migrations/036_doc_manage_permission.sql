-- 036_doc_manage_permission.sql — izin kelola dokumen (DMS) terpisah dari baca.
-- Tujuan: peran finance/auditor tetap boleh MELIHAT dokumen (client.view),
-- tetapi tidak boleh mengubah metadata/kerahasiaan, mengganti versi, atau
-- memindahkan workflow. Penegakan tetap di kode (internal/rbac + handler);
-- tabel ini cermin audit + basis UI /roles.

INSERT IGNORE INTO permissions(name, description)
VALUES ('doc.manage', 'Kelola dokumen DMS: metadata, kerahasiaan, versi, relasi, workflow');

INSERT IGNORE INTO role_permissions(role_id, permission_id)
SELECT r.id, p.id FROM roles r JOIN permissions p ON p.name='doc.manage'
WHERE r.name IN ('super_admin','office_admin','notary','substitute_notary','staff','doc_operator');
