-- Master data: payer deactivation and dated price versions for the service catalogue.

ALTER TABLE payers ADD COLUMN IF NOT EXISTS active BOOLEAN NOT NULL DEFAULT true;

CREATE TABLE IF NOT EXISTS service_price_versions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    service_type_id UUID NOT NULL REFERENCES service_types(id) ON DELETE CASCADE,
    price_cents     INTEGER NOT NULL CHECK (price_cents >= 0),
    valid_from      DATE NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (service_type_id, valid_from)
);

-- Every existing service type starts with its current price, valid since forever.
INSERT INTO service_price_versions (tenant_id, service_type_id, price_cents, valid_from)
SELECT tenant_id, id, price_cents, DATE '2000-01-01' FROM service_types
ON CONFLICT DO NOTHING;

GRANT SELECT, INSERT, UPDATE, DELETE ON service_price_versions TO matthias_app;
ALTER TABLE service_price_versions ENABLE ROW LEVEL SECURITY;
ALTER TABLE service_price_versions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON service_price_versions;
CREATE POLICY tenant_isolation ON service_price_versions
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- Price valid for a service type on a day. Days before the oldest version keep
-- that version's price, so a later change never rewrites the original price;
-- service types without versions fall back to the catalogue price.
CREATE OR REPLACE FUNCTION service_price_at(p_service_type_id UUID, p_day DATE) RETURNS INTEGER AS $$
    SELECT COALESCE(
        (SELECT v.price_cents FROM service_price_versions v
         WHERE v.service_type_id = p_service_type_id AND v.valid_from <= p_day
         ORDER BY v.valid_from DESC LIMIT 1),
        (SELECT v.price_cents FROM service_price_versions v
         WHERE v.service_type_id = p_service_type_id
         ORDER BY v.valid_from ASC LIMIT 1),
        (SELECT s.price_cents FROM service_types s WHERE s.id = p_service_type_id),
        0)
$$ LANGUAGE SQL STABLE;
