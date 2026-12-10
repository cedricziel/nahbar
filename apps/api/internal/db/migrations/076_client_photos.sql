-- Photo of a client (openspec change "kundenfoto").
--
-- At most one photo per client, kept apart from client_documents because a
-- photo is replaced and removed while a contract document is not. The image
-- lives in Postgres like every other upload and is part of the backup. The
-- change history records who set the photo and when, never the image: the
-- bytea column is excluded from the row image.
--
-- consent_confirmed_by is the login that confirmed the client's consent when
-- the photo was uploaded; created_at is the time of the photo now stored, so a
-- replacement renews it (the app uses it as the version of the image).
-- id is the client's id: the change history keys every entry by a uuid id, and
-- with the client's id the history of the photo is found under the client
-- (/history/client_photo/{clientId}).
CREATE TABLE client_photos (
    id                   UUID        GENERATED ALWAYS AS (client_id) STORED,
    tenant_id            UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id            UUID        NOT NULL,
    content_type         TEXT        NOT NULL CHECK (content_type IN ('image/jpeg', 'image/png')),
    size_bytes           INTEGER     NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 5242880),
    data                 BYTEA       NOT NULL,
    consent_confirmed_by UUID,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT client_photos_pkey PRIMARY KEY (tenant_id, client_id),
    CONSTRAINT client_photos_size_check CHECK (octet_length(data) = size_bytes),
    CONSTRAINT client_photos_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT client_photos_consent_fk FOREIGN KEY (tenant_id, consent_confirmed_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (consent_confirmed_by)
);

GRANT SELECT, INSERT, UPDATE, DELETE ON client_photos TO matthias_app;

ALTER TABLE client_photos ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_photos FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON client_photos;
CREATE POLICY tenant_isolation ON client_photos
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('client_photos', 'client_photo', 'data');

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- photos; otherwise unchanged from 072_employee_documents.sql.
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
        ELSE true
    END;
    IF live > 0 THEN
        RAISE EXCEPTION 'the history of a record that is still live cannot be erased' USING ERRCODE = '42501';
    END IF;
END;
$$;
