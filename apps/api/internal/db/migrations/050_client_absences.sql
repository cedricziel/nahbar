-- Planned absences of clients (openspec change "kundenabwesenheiten"): a
-- client is in hospital or on holiday from one day to another, and the visits
-- in between are suspended. The reason of a hospital stay is a health datum;
-- the table is tracked by track_entity, so the history keeps it as long as the
-- client's other records.
CREATE TABLE IF NOT EXISTS client_absences (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id  UUID NOT NULL,
    start_date DATE NOT NULL,
    end_date   DATE NOT NULL,
    reason     TEXT NOT NULL CHECK (reason IN ('urlaub', 'krankenhaus', 'reha', 'sonstiges')),
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT client_absences_range CHECK (end_date >= start_date),
    CONSTRAINT client_absences_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT client_absences_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);
CREATE INDEX IF NOT EXISTS client_absences_client_idx ON client_absences (tenant_id, client_id, start_date);

GRANT SELECT, INSERT, UPDATE, DELETE ON client_absences TO matthias_app;

ALTER TABLE client_absences ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_absences FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON client_absences;
CREATE POLICY tenant_isolation ON client_absences
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('client_absences', 'client_absence', '');
