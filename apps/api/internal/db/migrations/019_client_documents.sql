-- Contract documents of a client (Betreuungsvertrag, Abtretungserklärung,
-- Vollmacht, Datenschutzeinwilligung, other). Stored in Postgres like visit
-- attachments; the application role may only add and read them.
CREATE TABLE IF NOT EXISTS client_documents (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id    UUID NOT NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('betreuungsvertrag', 'abtretung', 'vollmacht', 'datenschutz', 'sonstiges')),
    content_type TEXT NOT NULL,
    filename     TEXT NOT NULL,
    size_bytes   INTEGER NOT NULL CHECK (size_bytes > 0),
    data         BYTEA NOT NULL,
    created_by   UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT client_documents_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT client_documents_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);

CREATE INDEX IF NOT EXISTS client_documents_client_idx ON client_documents (tenant_id, client_id, created_at);

GRANT SELECT, INSERT ON client_documents TO matthias_app;

ALTER TABLE client_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_documents FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON client_documents;
CREATE POLICY tenant_isolation ON client_documents
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);
