-- Which OAuth grant made an audited call. Like api_key_id this is a plain
-- column without a foreign key: the audit trail must keep naming the grant
-- after the grant or its client is cleaned up. The grant row names the client
-- and the user.
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS oauth_grant_id UUID;
