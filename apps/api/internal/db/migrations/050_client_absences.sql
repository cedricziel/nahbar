-- Planned absences of clients (openspec change "kundenabwesenheiten"): a
-- client is in hospital or on holiday from one day to another, and the visits
-- in between are suspended. The reason of a hospital stay is a health datum;
-- the table is tracked by track_entity, and the erasure of the client deletes
-- the rows, their history and the data copies in the audit log.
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

-- The audit entries of an absence hold its reason. The erasure of a client
-- empties them, also for absences lifted before (they name the client), as
-- scrub_audit_log does for the other records; the application role cannot
-- update audit_log, so a function does it.
CREATE OR REPLACE FUNCTION scrub_client_absence_audit(p_client_id UUID, p_keep_actions TEXT[]) RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
    scrubbed BIGINT;
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'scrub_client_absence_audit needs a tenant context' USING ERRCODE = '42501';
    END IF;
    UPDATE audit_log SET before = NULL, after = NULL
    WHERE tenant_id = v_tenant AND (before IS NOT NULL OR after IS NOT NULL)
      AND action <> ALL (p_keep_actions)
      AND entity = 'client_absence'
      AND (entity_id IN (SELECT id FROM client_absences WHERE tenant_id = v_tenant AND client_id = p_client_id)
           OR COALESCE(after, before) ->> 'clientId' = p_client_id::text);
    GET DIAGNOSTICS scrubbed = ROW_COUNT;
    RETURN scrubbed;
END;
$$;
REVOKE ALL ON FUNCTION scrub_client_absence_audit(UUID, TEXT[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION scrub_client_absence_audit(UUID, TEXT[]) TO matthias_app;

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- absences; otherwise unchanged from 049_erase_history_of_month_proofs_and_adjustments.sql.
CREATE OR REPLACE FUNCTION assert_history_erasable(p_tenant UUID, p_entity TEXT, p_ids UUID[]) RETURNS VOID
LANGUAGE plpgsql STABLE
SET search_path = public, pg_temp
AS $$
DECLARE
    live BIGINT;
BEGIN
    SELECT count(*) INTO live FROM unnest(p_ids) AS i(id) WHERE CASE p_entity
        WHEN 'client' THEN EXISTS (SELECT 1 FROM clients r WHERE r.tenant_id = p_tenant AND r.id = i.id)
            AND NOT person_erased(p_tenant, i.id, NULL)
        WHEN 'employee' THEN EXISTS (SELECT 1 FROM employees r WHERE r.tenant_id = p_tenant AND r.id = i.id)
            AND NOT person_erased(p_tenant, NULL, i.id)
        WHEN 'user' THEN EXISTS (SELECT 1 FROM users r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                 AND r.email NOT LIKE 'geloescht-%@invalid')
        WHEN 'assignment' THEN EXISTS (SELECT 1 FROM assignments r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                       AND NOT person_erased(p_tenant, r.client_id, r.employee_id))
        WHEN 'visit' THEN EXISTS (SELECT 1 FROM visits r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                  AND NOT person_erased(p_tenant, r.client_id, r.employee_id))
        WHEN 'visit_attachment' THEN EXISTS (SELECT 1 FROM visit_attachments r JOIN visits v ON v.tenant_id = r.tenant_id AND v.id = r.visit_id
                                             WHERE r.tenant_id = p_tenant AND r.id = i.id
                                               AND NOT person_erased(p_tenant, v.client_id, v.employee_id))
        WHEN 'client_document' THEN EXISTS (SELECT 1 FROM client_documents r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                            AND NOT person_erased(p_tenant, r.client_id, NULL))
        WHEN 'client_absence' THEN EXISTS (SELECT 1 FROM client_absences r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                           AND NOT person_erased(p_tenant, r.client_id, NULL))
        WHEN 'care_proof' THEN EXISTS (SELECT 1 FROM care_proofs r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                       AND NOT person_erased(p_tenant, r.client_id, NULL))
        WHEN 'budget_adjustment' THEN EXISTS (SELECT 1 FROM client_budget_adjustments r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                              AND NOT person_erased(p_tenant, r.client_id, NULL))
        WHEN 'absence' THEN EXISTS (SELECT 1 FROM absences r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                    AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'trip' THEN EXISTS (SELECT 1 FROM trips r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                 AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'travel_statement' THEN EXISTS (SELECT 1 FROM travel_statements r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                             AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'invoice' THEN EXISTS (SELECT 1 FROM invoices r WHERE r.tenant_id = p_tenant AND r.id = i.id)
        WHEN 'invoice_line' THEN EXISTS (SELECT 1 FROM invoice_lines r WHERE r.tenant_id = p_tenant AND r.id = i.id)
        ELSE true
    END;
    IF live > 0 THEN
        RAISE EXCEPTION 'the history of a record that is still live cannot be erased' USING ERRCODE = '42501';
    END IF;
END;
$$;
