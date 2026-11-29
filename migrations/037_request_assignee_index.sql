-- 037_request_assignee_index.sql — indeks untuk penugasan petugas & beban kerja.
-- Query: daftar "Tugas Saya" dan agregasi beban kerja per assignee.
CREATE INDEX idx_req_office_assignee ON service_requests (office_id, assignee_id);
