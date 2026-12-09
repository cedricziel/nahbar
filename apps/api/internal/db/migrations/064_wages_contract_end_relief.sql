-- Wages with a validity date, the end of a fixed-term contract and whether a
-- client uses the relief amount (openspec change "import-lohn-45b-befristung").
-- contract_end only warns when planning runs past it; exit_date stays the hard
-- limit. Wages live in their own table because they have a history. The
-- change history picks the columns and the table up through track_entity.
ALTER TABLE employees
    ADD COLUMN contract_end DATE,
    ADD CONSTRAINT employees_contract_end_check CHECK (contract_end IS NULL OR start_date IS NULL OR contract_end >= start_date);

CREATE TABLE employee_wages (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id   UUID NOT NULL,
    valid_from    DATE NOT NULL,
    hourly_cents  INTEGER CHECK (hourly_cents > 0),
    monthly_cents INTEGER CHECK (monthly_cents > 0),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_wages_amount_check CHECK (hourly_cents IS NOT NULL OR monthly_cents IS NOT NULL),
    CONSTRAINT employee_wages_once_per_day UNIQUE (tenant_id, employee_id, valid_from),
    CONSTRAINT employee_wages_employee_fk FOREIGN KEY (tenant_id, employee_id)
        REFERENCES employees (tenant_id, id) ON DELETE CASCADE
);

GRANT SELECT, INSERT, UPDATE, DELETE ON employee_wages TO matthias_app;

ALTER TABLE employee_wages ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_wages FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON employee_wages;
CREATE POLICY tenant_isolation ON employee_wages
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('employee_wages', 'employee_wage');

-- NULL means not recorded.
ALTER TABLE clients ADD COLUMN relief_in_use BOOLEAN;

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- wages; otherwise unchanged from 051_work_days.sql.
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
        WHEN 'work_day' THEN EXISTS (SELECT 1 FROM work_days r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                     AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'invoice' THEN EXISTS (SELECT 1 FROM invoices r WHERE r.tenant_id = p_tenant AND r.id = i.id)
        WHEN 'invoice_line' THEN EXISTS (SELECT 1 FROM invoice_lines r WHERE r.tenant_id = p_tenant AND r.id = i.id)
        WHEN 'employee_wage' THEN EXISTS (SELECT 1 FROM employee_wages r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                          AND NOT person_erased(p_tenant, NULL, r.employee_id))
        ELSE true
    END;
    IF live > 0 THEN
        RAISE EXCEPTION 'the history of a record that is still live cannot be erased' USING ERRCODE = '42501';
    END IF;
END;
$$;

