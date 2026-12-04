-- Invitation and reset links (#135). The app sends no email, so the office
-- hands a one-time link to the user, who sets the password through a public
-- endpoint.

-- Only the SHA-256 of a link is stored.
CREATE TABLE IF NOT EXISTS password_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL,
    purpose    TEXT NOT NULL CHECK (purpose IN ('invite','reset')),
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, user_id) REFERENCES users (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, created_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);
CREATE INDEX IF NOT EXISTS password_tokens_user_idx ON password_tokens (tenant_id, user_id);

GRANT SELECT, INSERT, UPDATE ON password_tokens TO matthias_app;
ALTER TABLE password_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE password_tokens FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON password_tokens;
CREATE POLICY tenant_isolation ON password_tokens
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- Redeeming runs before a tenant context exists. It consumes the link at
-- most once, even under concurrent requests, sets the password, revokes all
-- sessions and records the change. Links of users who may no longer sign in
-- are dead.
CREATE OR REPLACE FUNCTION redeem_password_token(p_token_hash TEXT, p_password_hash TEXT)
RETURNS TABLE (user_id UUID, tenant_id UUID)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public
AS $$
DECLARE
    t password_tokens;
BEGIN
    UPDATE password_tokens pt SET used_at = now()
    WHERE pt.token_hash = p_token_hash AND pt.used_at IS NULL AND pt.expires_at > now()
      AND user_can_sign_in(pt.user_id)
    RETURNING pt.* INTO t;
    IF NOT FOUND THEN
        RETURN;
    END IF;
    UPDATE users u SET password_hash = p_password_hash, password_changed_at = now()
    WHERE u.id = t.user_id;
    INSERT INTO audit_log (tenant_id, user_id, action, entity, entity_id, after)
    VALUES (t.tenant_id, t.user_id, 'set_password', 'user', t.user_id,
            jsonb_build_object('purpose', t.purpose));
    RETURN QUERY SELECT t.user_id, t.tenant_id;
END;
$$;
REVOKE ALL ON FUNCTION redeem_password_token(TEXT, TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION redeem_password_token(TEXT, TEXT) TO matthias_app;
