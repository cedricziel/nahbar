-- Documents of an employee and the review intervals per kind (openspec change
-- "mitarbeiter-dokumente"). Built like client_documents (019): the file lives in
-- Postgres and stays out of the change history (bytea columns are excluded).
-- Unlike client documents the application may delete and correct them: an
-- employee does not need a replaced document kept. Only a Fuehrungszeugnis may
-- be "inspected only", that is without a file.
CREATE TABLE employee_documents (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id  UUID NOT NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('fuehrerschein', 'fuehrungszeugnis', 'erste_hilfe', 'infektionsschutz',
                     'krankenversicherungskarte', 'personalausweis', 'berufsurkunde', 'schwerbehindertennachweis',
                     'rv_befreiung', 'geburtsurkunde_kind', 'sonstiges')),
    checked_on   DATE NOT NULL,
    valid_until  DATE,
    content_type TEXT,
    filename     TEXT,
    size_bytes   INTEGER CHECK (size_bytes > 0),
    data         BYTEA,
    note         TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    created_by   UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_documents_file_check CHECK (
        (data IS NULL) = (content_type IS NULL) AND (data IS NULL) = (filename IS NULL) AND (data IS NULL) = (size_bytes IS NULL)),
    CONSTRAINT employee_documents_file_required CHECK (data IS NOT NULL OR kind = 'fuehrungszeugnis'),
    CONSTRAINT employee_documents_valid_check CHECK (valid_until IS NULL OR valid_until >= checked_on),
    CONSTRAINT employee_documents_employee_fk FOREIGN KEY (tenant_id, employee_id)
        REFERENCES employees (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT employee_documents_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);

CREATE INDEX employee_documents_employee_idx ON employee_documents (tenant_id, employee_id, kind, checked_on DESC);

GRANT SELECT, INSERT, DELETE ON employee_documents TO matthias_app;
GRANT UPDATE (checked_on, valid_until, note) ON employee_documents TO matthias_app;

ALTER TABLE employee_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_documents FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON employee_documents;
CREATE POLICY tenant_isolation ON employee_documents
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('employee_documents', 'employee_document', 'data');

-- The review interval of a kind in months; NULL months means no interval. A kind
-- without a row uses the default of the application (24 months for the driving
-- licence, the police certificate and first aid, otherwise none).
CREATE TABLE employee_document_intervals (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind      TEXT NOT NULL CHECK (kind IN ('fuehrerschein', 'fuehrungszeugnis', 'erste_hilfe', 'infektionsschutz',
                  'krankenversicherungskarte', 'personalausweis', 'berufsurkunde', 'schwerbehindertennachweis',
                  'rv_befreiung', 'geburtsurkunde_kind', 'sonstiges')),
    months    INTEGER CHECK (months BETWEEN 1 AND 120),
    CONSTRAINT employee_document_intervals_kind UNIQUE (tenant_id, kind)
);

GRANT SELECT, INSERT, UPDATE, DELETE ON employee_document_intervals TO matthias_app;

ALTER TABLE employee_document_intervals ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_document_intervals FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON employee_document_intervals;
CREATE POLICY tenant_isolation ON employee_document_intervals
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('employee_document_intervals', 'employee_document_interval');

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- documents; otherwise unchanged from 071_employee_personnel.sql.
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
        WHEN 'employee_document' THEN EXISTS (SELECT 1 FROM employee_documents r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                              AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'employee_personnel' THEN EXISTS (SELECT 1 FROM employee_personnel r WHERE r.tenant_id = p_tenant AND r.employee_id = i.id
                                               AND NOT person_erased(p_tenant, NULL, r.employee_id))
        ELSE true
    END;
    IF live > 0 THEN
        RAISE EXCEPTION 'the history of a record that is still live cannot be erased' USING ERRCODE = '42501';
    END IF;
END;
$$;

