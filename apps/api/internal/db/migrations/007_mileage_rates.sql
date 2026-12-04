-- Kilometerpauschale per tenant with a validity date. A trip is priced with the
-- latest rate whose valid_from is on or before the trip date; tenants without a
-- row fall back to the application default (0,30 EUR).
CREATE TABLE IF NOT EXISTS mileage_rates (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    valid_from DATE NOT NULL,
    rate_cents INTEGER NOT NULL CHECK (rate_cents BETWEEN 1 AND 500),
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, valid_from)
);

GRANT SELECT, INSERT, UPDATE ON mileage_rates TO matthias_app;

ALTER TABLE mileage_rates ENABLE ROW LEVEL SECURITY;
ALTER TABLE mileage_rates FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON mileage_rates;
CREATE POLICY tenant_isolation ON mileage_rates
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);
