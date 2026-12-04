-- Write actions the assistant's language model asked for. They run only after
-- the same user confirms them (POST /api/v1/assistant/confirm); the row id is
-- the single-use, short-lived confirmation token.
CREATE TABLE IF NOT EXISTS assistant_pending_actions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tool        TEXT NOT NULL,
    args        JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at  TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS assistant_pending_actions_expiry_idx ON assistant_pending_actions (expires_at);

GRANT SELECT, INSERT, UPDATE, DELETE ON assistant_pending_actions TO matthias_app;

ALTER TABLE assistant_pending_actions ENABLE ROW LEVEL SECURITY;
ALTER TABLE assistant_pending_actions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assistant_pending_actions;
CREATE POLICY tenant_isolation ON assistant_pending_actions
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);
