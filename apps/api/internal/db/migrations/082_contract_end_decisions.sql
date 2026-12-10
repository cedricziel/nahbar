-- Decision on a fixed-term contract (openspec change "befristung-entscheidung").
--
-- Four calendar months before contract_end the office is asked whether the
-- employee is taken on, extended or lets the contract run out. The question is
-- computed when it is read; this table holds the answers. An answer belongs to
-- the contract end it was given for, so an extension asks again for the new end.
-- It is a personnel datum of the employee like their wage: it goes with the
-- employee in the data access and in the erasure.
CREATE TABLE employee_contract_decisions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id      UUID NOT NULL,
    contract_end     DATE NOT NULL,
    decision         TEXT NOT NULL CHECK (decision IN ('uebernehmen', 'verlaengern', 'auslaufen')),
    new_contract_end DATE,
    note             TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    decided_by       UUID,
    decided_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_contract_decisions_once UNIQUE (tenant_id, employee_id, contract_end),
    CONSTRAINT employee_contract_decisions_extension_check CHECK (
        (decision = 'verlaengern') = (new_contract_end IS NOT NULL)
        AND (new_contract_end IS NULL OR new_contract_end > contract_end)),
    CONSTRAINT employee_contract_decisions_employee_fk FOREIGN KEY (tenant_id, employee_id)
        REFERENCES employees (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT employee_contract_decisions_decided_by_fk FOREIGN KEY (tenant_id, decided_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (decided_by)
);

GRANT SELECT, INSERT, DELETE ON employee_contract_decisions TO matthias_app;

ALTER TABLE employee_contract_decisions ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_contract_decisions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON employee_contract_decisions;
CREATE POLICY tenant_isolation ON employee_contract_decisions
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('employee_contract_decisions', 'employee_contract_decision');

-- The reminder "decide on the fixed term" is a notice about an employee and the
-- contract end it asks about, not a visit. The index gives each login at most
-- one such notice per employee and contract end, also when two requests create
-- it at the same time.
ALTER TABLE notices
    ADD COLUMN employee_id  UUID,
    ADD COLUMN contract_end DATE,
    ADD CONSTRAINT notices_employee_fk FOREIGN KEY (tenant_id, employee_id)
        REFERENCES employees (tenant_id, id) ON DELETE CASCADE;

CREATE UNIQUE INDEX notices_contract_decision_idx
    ON notices (tenant_id, user_id, employee_id, contract_end) WHERE kind = 'contract_decision_due';

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- contract decisions; otherwise unchanged from 076_client_photos.sql.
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
        WHEN 'client_photo' THEN EXISTS (SELECT 1 FROM client_photos r WHERE r.tenant_id = p_tenant AND r.id = i.id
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
        WHEN 'employee_document' THEN EXISTS (SELECT 1 FROM employee_documents r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                              AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'employee_personnel' THEN EXISTS (SELECT 1 FROM employee_personnel r WHERE r.tenant_id = p_tenant AND r.employee_id = i.id
                                               AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'employee_contract_decision' THEN EXISTS (SELECT 1 FROM employee_contract_decisions r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                                       AND NOT person_erased(p_tenant, NULL, r.employee_id))
        ELSE true
    END;
    IF live > 0 THEN
        RAISE EXCEPTION 'the history of a record that is still live cannot be erased' USING ERRCODE = '42501';
    END IF;
END;
$$;
