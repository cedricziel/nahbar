-- Import presets (openspec change "csv-import"): a saved column mapping per
-- tenant and kind. A preset holds only the column headers and the target
-- fields, never data rows, and is invisible to every other tenant.
CREATE TABLE IF NOT EXISTS import_presets (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('clients', 'employees', 'assignments')),
    name       TEXT NOT NULL CHECK (btrim(name) <> '' AND char_length(name) <= 80),
    mapping    JSONB NOT NULL,
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT import_presets_tenant_name UNIQUE (tenant_id, kind, name),
    CONSTRAINT import_presets_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);
CREATE INDEX IF NOT EXISTS import_presets_tenant_kind_idx ON import_presets (tenant_id, kind, lower(name));

GRANT SELECT, INSERT, UPDATE, DELETE ON import_presets TO matthias_app;

ALTER TABLE import_presets ENABLE ROW LEVEL SECURITY;
ALTER TABLE import_presets FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON import_presets;
CREATE POLICY tenant_isolation ON import_presets
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- An invitation address must be unique across the whole system, so a preview
-- can report a duplicate before it writes anything. The users table is hidden
-- behind row-level security, so the check runs as a narrow definer function.
CREATE OR REPLACE FUNCTION email_in_use(p_email TEXT)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT EXISTS (SELECT 1 FROM users WHERE lower(email) = lower(btrim(p_email)));
$$;
REVOKE ALL ON FUNCTION email_in_use(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION email_in_use(TEXT) TO matthias_app;
