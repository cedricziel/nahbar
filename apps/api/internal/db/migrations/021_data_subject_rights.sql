-- Data subject rights (#139): clients and employees can be archived and,
-- once every retention period is over, anonymised.

-- archived_at: hidden from lists and planning, read-only, data without a
-- retention duty already removed. care_records_erased_at: visit notes,
-- signatures, photos and voice memos are gone. anonymized_at: name, address
-- and documents are replaced or gone.
ALTER TABLE clients ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ;
ALTER TABLE clients ADD COLUMN IF NOT EXISTS care_records_erased_at TIMESTAMPTZ;
ALTER TABLE clients ADD COLUMN IF NOT EXISTS anonymized_at TIMESTAMPTZ;
ALTER TABLE employees ADD COLUMN IF NOT EXISTS archived_at TIMESTAMPTZ;
ALTER TABLE employees ADD COLUMN IF NOT EXISTS anonymized_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS clients_archived_idx ON clients (tenant_id) WHERE archived_at IS NOT NULL AND anonymized_at IS NULL;
CREATE INDEX IF NOT EXISTS employees_archived_idx ON employees (tenant_id) WHERE archived_at IS NOT NULL AND anonymized_at IS NULL;

-- Retention periods in years, counted from the end of the calendar year of
-- the last record of their kind. Billing records: § 147 AO, § 257 HGB.
ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS care_record_retention_years INTEGER NOT NULL DEFAULT 3
        CHECK (care_record_retention_years BETWEEN 1 AND 30),
    ADD COLUMN IF NOT EXISTS billing_record_retention_years INTEGER NOT NULL DEFAULT 10
        CHECK (billing_record_retention_years BETWEEN 10 AND 30);
GRANT UPDATE (care_record_retention_years, billing_record_retention_years) ON tenants TO matthias_app;

-- The application role may not rename logins nor delete attachments and
-- documents. These functions do exactly that for one erased person, and only
-- within the tenant of the current transaction.

-- Blocks and pseudonymises the logins of a client or employee and drops
-- their password, API keys and open links. Returns the number of logins.
CREATE OR REPLACE FUNCTION erase_logins(p_client_id UUID, p_employee_id UUID)
RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
    v_ids UUID[];
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'erase_logins needs a tenant context';
    END IF;
    SELECT coalesce(array_agg(id), '{}') INTO v_ids FROM users
    WHERE tenant_id = v_tenant
      AND (client_id = p_client_id OR employee_id = p_employee_id);
    DELETE FROM api_keys WHERE tenant_id = v_tenant AND user_id = ANY (v_ids);
    DELETE FROM password_tokens WHERE tenant_id = v_tenant AND user_id = ANY (v_ids);
    UPDATE users SET active = false, password_hash = NULL, name = 'Gelöscht',
                     email = 'geloescht-' || id::text || '@invalid'
    WHERE tenant_id = v_tenant AND id = ANY (v_ids);
    RETURN cardinality(v_ids);
END;
$$;
REVOKE ALL ON FUNCTION erase_logins(UUID, UUID) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION erase_logins(UUID, UUID) TO matthias_app;

-- Deletes the photos and voice memos of a client's visits.
CREATE OR REPLACE FUNCTION erase_visit_attachments(p_client_id UUID)
RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
    v_count INTEGER;
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'erase_visit_attachments needs a tenant context';
    END IF;
    DELETE FROM visit_attachments a USING visits v
    WHERE a.tenant_id = v_tenant AND v.tenant_id = v_tenant
      AND a.visit_id = v.id AND v.client_id = p_client_id;
    GET DIAGNOSTICS v_count = ROW_COUNT;
    RETURN v_count;
END;
$$;
REVOKE ALL ON FUNCTION erase_visit_attachments(UUID) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION erase_visit_attachments(UUID) TO matthias_app;

-- Deletes the contract documents of a client.
CREATE OR REPLACE FUNCTION erase_client_documents(p_client_id UUID)
RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
    v_count INTEGER;
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'erase_client_documents needs a tenant context';
    END IF;
    DELETE FROM client_documents WHERE tenant_id = v_tenant AND client_id = p_client_id;
    GET DIAGNOSTICS v_count = ROW_COUNT;
    RETURN v_count;
END;
$$;
REVOKE ALL ON FUNCTION erase_client_documents(UUID) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION erase_client_documents(UUID) TO matthias_app;
