-- Photos and voice memos captured during a visit. The files live in Postgres
-- (bytea): one host, one backup, and the tenant row-level security covers them
-- like every other business table. The application role may only add and read
-- them, so a Leistungsnachweis cannot be altered afterwards.
CREATE TABLE IF NOT EXISTS visit_attachments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    visit_id     UUID NOT NULL REFERENCES visits(id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('photo', 'voice')),
    content_type TEXT NOT NULL,
    filename     TEXT NOT NULL,
    size_bytes   INTEGER NOT NULL CHECK (size_bytes > 0),
    data         BYTEA NOT NULL,
    created_by   UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS visit_attachments_visit_idx ON visit_attachments (tenant_id, visit_id, created_at);

GRANT SELECT, INSERT ON visit_attachments TO matthias_app;

ALTER TABLE visit_attachments ENABLE ROW LEVEL SECURITY;
ALTER TABLE visit_attachments FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON visit_attachments
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);
