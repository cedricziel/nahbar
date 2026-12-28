-- Abtretungserklärung je Budget (openspec change "abtretung-bei-unterschrift").
--
-- A client declares per budget that the Pflegekasse pays the provider. The
-- table replaces clients.assignment_signed, assignment_valid_from and
-- assignment_valid_until, which knew one declaration without a budget. Those
-- columns keep their last state and are no longer read or written.
--
-- valid_from is NULL only for declarations taken over from those columns; the
-- API asks for it. The periods of one client and budget never overlap: the
-- handler checks it under a lock on the client row, because btree_gist is not
-- installed.
ALTER TABLE client_documents ADD CONSTRAINT client_documents_tenant_key UNIQUE (tenant_id, id);

CREATE TABLE assignment_declarations (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id   UUID        NOT NULL,
    budget      TEXT        NOT NULL CHECK (budget IN ('entlastung', 'verhinderung', 'umwandlung')),
    source      TEXT        NOT NULL DEFAULT 'paper' CHECK (source IN ('paper')),
    valid_from  DATE,
    valid_until DATE,
    document_id UUID,
    created_by  UUID,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT assignment_declarations_period CHECK (valid_until IS NULL OR valid_from IS NULL OR valid_until >= valid_from),
    CONSTRAINT assignment_declarations_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT assignment_declarations_document_fk FOREIGN KEY (tenant_id, document_id)
        REFERENCES client_documents (tenant_id, id) ON DELETE SET NULL (document_id),
    CONSTRAINT assignment_declarations_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);
CREATE INDEX assignment_declarations_client_idx ON assignment_declarations (tenant_id, client_id, budget, valid_from);

GRANT SELECT, INSERT, UPDATE ON assignment_declarations TO matthias_app;

ALTER TABLE assignment_declarations ENABLE ROW LEVEL SECURITY;
ALTER TABLE assignment_declarations FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON assignment_declarations;
CREATE POLICY tenant_isolation ON assignment_declarations
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('assignment_declarations', 'assignment_declaration', '');

-- Only clients billed by Abtretung have a declaration somebody confirmed:
-- assignment_signed is true by default, also for clients billed privately. The
-- conversion is not a change anybody made, so it stays out of the history.
ALTER TABLE assignment_declarations DISABLE TRIGGER entity_change;
INSERT INTO assignment_declarations (tenant_id, client_id, budget, valid_from, valid_until, document_id)
SELECT c.tenant_id, c.id, 'entlastung', c.assignment_valid_from, c.assignment_valid_until,
       (SELECT d.id FROM client_documents d WHERE d.tenant_id = c.tenant_id AND d.client_id = c.id AND d.kind = 'abtretung'
        ORDER BY d.created_at DESC, d.id LIMIT 1)
FROM clients c
WHERE c.billing_mode = 'assignment' AND c.assignment_signed;
ALTER TABLE assignment_declarations ENABLE TRIGGER entity_change;

-- Whether the client's declarations for a budget cover every day of a period.
-- Two that follow each other cover it together.
CREATE FUNCTION assignment_covers(p_client_id UUID, p_budget TEXT, p_from DATE, p_until DATE) RETURNS BOOLEAN AS $$
    SELECT COALESCE(range_agg(daterange(d.valid_from, d.valid_until, '[]')) @> daterange(p_from, p_until, '[]'), false)
    FROM assignment_declarations d WHERE d.client_id = p_client_id AND d.budget = p_budget
$$ LANGUAGE SQL STABLE;

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- declarations, in place as in migration 088.
DO $$
DECLARE
    def TEXT := pg_get_functiondef('assert_history_erasable(uuid, text, uuid[])'::regprocedure);
BEGIN
    IF position('        ELSE true' IN def) = 0 THEN
        RAISE EXCEPTION 'migration 094 does not recognise assert_history_erasable';
    END IF;
    EXECUTE replace(def, '        ELSE true',
        E'        WHEN \'assignment_declaration\' THEN EXISTS (SELECT 1 FROM assignment_declarations r WHERE r.tenant_id = p_tenant AND r.id = i.id\n'
        || E'                                               AND NOT person_erased(p_tenant, r.client_id, NULL))\n'
        || E'        ELSE true');
END
$$;
