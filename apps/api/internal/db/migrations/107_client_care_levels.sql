-- Care level history (openspec change "kundennummer-und-pflegegrad"): each
-- entry holds from valid_from until the day before the next one; NULL is a
-- level whose first day is not known.
CREATE TABLE client_care_levels (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id  UUID        NOT NULL,
    care_level SMALLINT    NOT NULL CHECK (care_level BETWEEN 0 AND 5),
    valid_from DATE,
    CONSTRAINT client_care_levels_day_key UNIQUE NULLS NOT DISTINCT (client_id, valid_from),
    CONSTRAINT client_care_levels_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE
);
GRANT SELECT, INSERT, UPDATE, DELETE ON client_care_levels TO matthias_app;
ALTER TABLE client_care_levels ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_care_levels FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON client_care_levels
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- Nobody edited these entries, so they stay out of the change history. New
-- tables are tracked at once; track_entity below puts the trigger back.
DROP TRIGGER IF EXISTS entity_change ON client_care_levels;
INSERT INTO client_care_levels (tenant_id, client_id, care_level, valid_from)
SELECT tenant_id, id, care_level, care_level_since FROM clients WHERE anonymized_at IS NULL;

SELECT track_entity('client_care_levels', 'client_care_level', '');

-- The entry that holds on a day; no row before the first one.
CREATE OR REPLACE FUNCTION client_care_level_on(p_client_id UUID, p_day DATE)
RETURNS TABLE (care_level INTEGER, valid_from DATE) AS $$
    SELECT l.care_level::integer, l.valid_from FROM client_care_levels l
    WHERE l.client_id = p_client_id AND (l.valid_from IS NULL OR l.valid_from <= p_day)
    ORDER BY l.valid_from DESC NULLS LAST
    LIMIT 1
$$ LANGUAGE SQL STABLE;

-- clients.care_level and care_level_since start the history of a new client.
-- Afterwards they only repeat the level as of the last change, for a rollback
-- to an older version: an entry that starts later does not reach them.
CREATE OR REPLACE FUNCTION start_care_level_history() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    INSERT INTO client_care_levels (tenant_id, client_id, care_level, valid_from)
    VALUES (NEW.tenant_id, NEW.id, NEW.care_level, NEW.care_level_since);
    RETURN NULL;
END;
$$;
CREATE TRIGGER clients_care_level_history AFTER INSERT ON clients
    FOR EACH ROW EXECUTE FUNCTION start_care_level_history();

-- The audit entries of a care level hold health data. The erasure of a client
-- empties them, also for entries deleted before, like the absences in
-- migration 050.
CREATE OR REPLACE FUNCTION scrub_client_care_level_audit(p_client_id UUID, p_keep_actions TEXT[]) RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
    scrubbed BIGINT;
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'scrub_client_care_level_audit needs a tenant context' USING ERRCODE = '42501';
    END IF;
    UPDATE audit_log SET before = NULL, after = NULL
    WHERE tenant_id = v_tenant AND (before IS NOT NULL OR after IS NOT NULL)
      AND action <> ALL (p_keep_actions)
      AND entity = 'client_care_level'
      AND (entity_id IN (SELECT id FROM client_care_levels WHERE tenant_id = v_tenant AND client_id = p_client_id)
           OR COALESCE(after, before) ->> 'clientId' = p_client_id::text);
    GET DIAGNOSTICS scrubbed = ROW_COUNT;
    RETURN scrubbed;
END;
$$;
REVOKE ALL ON FUNCTION scrub_client_care_level_audit(UUID, TEXT[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION scrub_client_care_level_audit(UUID, TEXT[]) TO matthias_app;

-- assert_history_erasable refuses an entity it does not know, see migration 088.
DO $$
DECLARE
    def TEXT := pg_get_functiondef('assert_history_erasable(uuid, text, uuid[])'::regprocedure);
BEGIN
    IF position('        ELSE true' IN def) = 0 THEN
        RAISE EXCEPTION 'migration 107 does not recognise assert_history_erasable';
    END IF;
    EXECUTE replace(def, '        ELSE true',
        E'        WHEN \'client_care_level\' THEN EXISTS (SELECT 1 FROM client_care_levels r WHERE r.tenant_id = p_tenant AND r.id = i.id\n'
        || E'                                              AND NOT person_erased(p_tenant, r.client_id, NULL))\n'
        || E'        ELSE true');
END
$$;
