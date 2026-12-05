-- Budget amounts with a validity date (§ 45b and § 42a SGB XI). The latest
-- row whose valid_from is on or before a day applies; a tenant row beats a
-- default row of the same date. A change in the law is a new default row.
CREATE TABLE IF NOT EXISTS budget_rate_defaults (
    kind         TEXT NOT NULL CHECK (kind IN ('entlastung', 'verhinderung')),
    valid_from   DATE NOT NULL,
    amount_cents INTEGER NOT NULL CHECK (amount_cents >= 0),
    source       TEXT NOT NULL,
    PRIMARY KEY (kind, valid_from)
);

INSERT INTO budget_rate_defaults (kind, valid_from, amount_cents, source) VALUES
    ('entlastung',   '2017-01-01', 12500,  '§ 45b Abs. 1 SGB XI, 125 EUR monatlich'),
    ('entlastung',   '2025-01-01', 13100,  '§ 45b Abs. 1 SGB XI, 131 EUR monatlich (BAnz AT 12.12.2024 B7)'),
    ('verhinderung', '2017-01-01', 161200, '§ 39 SGB XI, 1.612 EUR je Kalenderjahr'),
    ('verhinderung', '2025-01-01', 168500, '§ 39 SGB XI, 1.685 EUR je Kalenderjahr'),
    ('verhinderung', '2025-07-01', 353900, '§ 42a SGB XI, Gemeinsamer Jahresbetrag 3.539 EUR je Kalenderjahr')
ON CONFLICT (kind, valid_from) DO NOTHING;

GRANT SELECT ON budget_rate_defaults TO matthias_app;

CREATE TABLE IF NOT EXISTS budget_rates (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind         TEXT NOT NULL CHECK (kind IN ('entlastung', 'verhinderung')),
    valid_from   DATE NOT NULL,
    amount_cents INTEGER NOT NULL CHECK (amount_cents >= 0),
    created_by   UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, kind, valid_from),
    CONSTRAINT budget_rates_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);

GRANT SELECT, INSERT, UPDATE ON budget_rates TO matthias_app;

ALTER TABLE budget_rates ENABLE ROW LEVEL SECURITY;
ALTER TABLE budget_rates FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON budget_rates;
CREATE POLICY tenant_isolation ON budget_rates
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- A client's own amounts become optional: NULL follows the tenant and legal
-- amounts. The former defaults were copies of the legal amount, not choices,
-- and 0 meant "not checked" or was never set.
ALTER TABLE clients ALTER COLUMN budget_cents DROP NOT NULL;
ALTER TABLE clients ALTER COLUMN budget_cents DROP DEFAULT;
ALTER TABLE clients ALTER COLUMN verhinderung_budget_cents DROP NOT NULL;
ALTER TABLE clients ALTER COLUMN verhinderung_budget_cents DROP DEFAULT;
UPDATE clients SET budget_cents = NULL WHERE budget_cents IN (0, 13100);
UPDATE clients SET verhinderung_budget_cents = NULL WHERE verhinderung_budget_cents IN (0, 161200);
