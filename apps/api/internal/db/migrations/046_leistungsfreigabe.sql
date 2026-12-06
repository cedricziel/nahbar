-- Client signatures and the monthly release of the service proof (openspec
-- change "leistungsfreigabe"). visits and tenants stay tracked by
-- track_entity, so their new columns enter the change history on their own.

-- When a visit was signed and where: "carer_device" is the signature taken at
-- check-out, "client_app" the one the client gave later in her own app. Visits
-- signed before this column existed keep signed_at NULL and count as signed on
-- the carer's device.
ALTER TABLE visits
    ADD COLUMN IF NOT EXISTS signed_at        TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS signature_source TEXT NOT NULL DEFAULT ''
        CHECK (signature_source IN ('', 'carer_device', 'client_app')),
    ADD COLUMN IF NOT EXISTS reviewed_at      TIMESTAMPTZ;

-- The first month the monthly release applies to. Months before it have no
-- release and are billed as before. Existing tenants start with the month after
-- the migration, because the visits of the current month predate the review
-- step; tenants created later start with their month of creation.
ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS proof_gate_from DATE NOT NULL
        DEFAULT date_trunc('month', now() + interval '1 month')::date
        CHECK (EXTRACT(DAY FROM proof_gate_from) = 1);
ALTER TABLE tenants
    ALTER COLUMN proof_gate_from SET DEFAULT date_trunc('month', now())::date;

-- What was done to the service proof of one client in one month. The status is
-- derived: only the monthly signature, the paper note and the lock are stored.
CREATE TABLE IF NOT EXISTS care_proofs (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id      UUID NOT NULL,
    month          DATE NOT NULL CHECK (EXTRACT(DAY FROM month) = 1),
    signed_at      TIMESTAMPTZ,
    signature_data TEXT NOT NULL DEFAULT '',
    paper_at       TIMESTAMPTZ,
    paper_by       UUID,
    locked_at      TIMESTAMPTZ,
    locked_by      UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT care_proofs_one_per_month UNIQUE (tenant_id, client_id, month),
    CONSTRAINT care_proofs_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT care_proofs_paper_by_fk FOREIGN KEY (tenant_id, paper_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (paper_by),
    CONSTRAINT care_proofs_locked_by_fk FOREIGN KEY (tenant_id, locked_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (locked_by)
);

GRANT SELECT, INSERT, UPDATE ON care_proofs TO matthias_app;

ALTER TABLE care_proofs ENABLE ROW LEVEL SECURITY;
ALTER TABLE care_proofs FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON care_proofs;
CREATE POLICY tenant_isolation ON care_proofs
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('care_proofs', 'care_proof', 'signature_data');
