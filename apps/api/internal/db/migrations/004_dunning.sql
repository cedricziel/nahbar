-- Mahnwesen: dunning escalation history per invoice and per-tenant fee defaults.
ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS dunning_fee1_cents INTEGER NOT NULL DEFAULT 0   CHECK (dunning_fee1_cents >= 0),
    ADD COLUMN IF NOT EXISTS dunning_fee2_cents INTEGER NOT NULL DEFAULT 500 CHECK (dunning_fee2_cents >= 0),
    ADD COLUMN IF NOT EXISTS dunning_fee3_cents INTEGER NOT NULL DEFAULT 1000 CHECK (dunning_fee3_cents >= 0);

CREATE TABLE IF NOT EXISTS dunning_entries (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    level      INTEGER NOT NULL CHECK (level BETWEEN 1 AND 3),
    fee_cents  INTEGER NOT NULL DEFAULT 0 CHECK (fee_cents >= 0),
    sent_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    note       TEXT NOT NULL DEFAULT '',
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    -- Each level is sent at most once; also guards concurrent escalations.
    UNIQUE (invoice_id, level)
);
CREATE INDEX IF NOT EXISTS dunning_entries_tenant_sent_idx ON dunning_entries (tenant_id, sent_at DESC);

GRANT SELECT, INSERT ON dunning_entries TO matthias_app;

ALTER TABLE dunning_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE dunning_entries FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON dunning_entries;
CREATE POLICY tenant_isolation ON dunning_entries
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);
