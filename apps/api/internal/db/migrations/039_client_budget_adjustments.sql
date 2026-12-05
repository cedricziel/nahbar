-- What the account cannot know from this tenant's invoices: a carry-over into
-- a year fixed by the office (e.g. from the payer's statement) and amounts the
-- client used at other providers.
CREATE TABLE IF NOT EXISTS client_budget_adjustments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id    UUID NOT NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('carry_over', 'external_use')),
    fund         TEXT NOT NULL CHECK (fund IN ('entlastung', 'verhinderung')),
    year         INTEGER NOT NULL CHECK (year BETWEEN 2000 AND 2100),
    used_on      DATE,
    amount_cents INTEGER NOT NULL CHECK (amount_cents BETWEEN 0 AND 10000000),
    note         TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    created_by   UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT client_budget_adjustments_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT client_budget_adjustments_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by),
    CONSTRAINT client_budget_adjustments_carry_over CHECK (kind <> 'carry_over' OR (fund = 'entlastung' AND used_on IS NULL)),
    CONSTRAINT client_budget_adjustments_external CHECK (
        kind <> 'external_use' OR (used_on IS NOT NULL AND EXTRACT(YEAR FROM used_on) = year))
);

CREATE UNIQUE INDEX IF NOT EXISTS client_budget_adjustments_one_carry_over
    ON client_budget_adjustments (tenant_id, client_id, year) WHERE kind = 'carry_over';
CREATE INDEX IF NOT EXISTS client_budget_adjustments_client_idx
    ON client_budget_adjustments (tenant_id, client_id);

GRANT SELECT, INSERT, UPDATE, DELETE ON client_budget_adjustments TO matthias_app;

ALTER TABLE client_budget_adjustments ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_budget_adjustments FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON client_budget_adjustments;
CREATE POLICY tenant_isolation ON client_budget_adjustments
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('client_budget_adjustments', 'budget_adjustment');
