-- Which API key and role performed an audited action. api_key_id is a plain
-- column without a foreign key: revoking a key deletes its row, and the audit
-- trail must keep naming the key that made a call after that.
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS api_key_id UUID;
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS role TEXT;
