-- Personnel record of an employee and the full-time hours of a tenant (openspec
-- change "mitarbeiter-erfassung").
--
-- employee_personnel holds what the personnel form asks: birth name, address,
-- emergency contact, severe disability (a health datum, Art. 9 GDPR), social
-- security number, tax id and bank account. It lives apart from employees because
-- the row image of employees is the content of the employee.* webhooks, of the
-- history and of the MCP tools. Nothing of this table leaves through them:
--   * the history records the names of the changed fields, never a value
--     (record_entity_field_names writes before and after as NULL);
--   * the table is not a webhook entity;
--   * the table is listed in history_field_only_tables, which the automatic
--     tracking leaves alone, because it would put the value-recording trigger on it.

ALTER TABLE tenants
    ADD COLUMN full_time_weekly_hours NUMERIC(4,2) NOT NULL DEFAULT 40
        CONSTRAINT tenants_full_time_weekly_hours_check CHECK (full_time_weekly_hours BETWEEN 10 AND 48);

GRANT UPDATE (full_time_weekly_hours) ON tenants TO matthias_app;

-- Tables whose history names the changed fields and never their values.
CREATE TABLE IF NOT EXISTS history_field_only_tables (
    table_name TEXT PRIMARY KEY,
    reason     TEXT NOT NULL CHECK (btrim(reason) <> '')
);
INSERT INTO history_field_only_tables (table_name, reason)
VALUES ('employee_personnel', 'personnel record: the history names the changed fields, never their values')
ON CONFLICT (table_name) DO NOTHING;

-- Unchanged from 040_auto_track_entities.sql, except that a table in
-- history_field_only_tables is left alone.
CREATE OR REPLACE FUNCTION track_tenant_tables() RETURNS VOID
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
DECLARE
    t        RECORD;
    args     TEXT[];
    entity   TEXT;
    have     TEXT;
    want     TEXT;
BEGIN
    FOR t IN
        SELECT c.oid, c.relname
        FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p') AND NOT c.relispartition
          AND EXISTS (SELECT 1 FROM pg_attribute a
                      WHERE a.attrelid = c.oid AND a.attname = 'tenant_id' AND a.attnum > 0 AND NOT a.attisdropped)
          AND NOT EXISTS (SELECT 1 FROM history_exempt_tables e WHERE e.table_name = c.relname)
          AND NOT EXISTS (SELECT 1 FROM history_field_only_tables f WHERE f.table_name = c.relname)
        ORDER BY c.relname
    LOOP
        IF NOT EXISTS (SELECT 1 FROM pg_attribute a
                       WHERE a.attrelid = t.oid AND a.attname = 'id' AND a.atttypid = 'uuid'::regtype
                         AND a.attnum > 0 AND NOT a.attisdropped) THEN
            RAISE EXCEPTION 'table % has tenant_id but no uuid column id, so its changes cannot be recorded; give it an id or list it in history_exempt_tables with a reason', t.relname
                USING ERRCODE = '55000';
        END IF;

        -- tgargs holds the entity name and the excluded columns, separated by NUL.
        SELECT regexp_split_to_array(encode(g.tgargs, 'escape'), '\\000') INTO args
        FROM pg_trigger g
        WHERE g.tgrelid = t.oid AND g.tgfoid = 'record_entity_change'::regproc AND g.tgname = 'entity_change';

        entity := coalesce(nullif(args[1], ''), t.relname);
        have := array_to_string(ARRAY(SELECT DISTINCT x FROM unnest(string_to_array(coalesce(args[2], ''), ',')) x
                                      WHERE x <> '' ORDER BY x), ',');
        want := array_to_string(ARRAY(
            SELECT DISTINCT x FROM (
                SELECT unnest(string_to_array(coalesce(args[2], ''), ',')) AS x
                UNION ALL
                SELECT a.attname::text FROM pg_attribute a
                WHERE a.attrelid = t.oid AND a.attnum > 0 AND NOT a.attisdropped
                  AND ((a.attname ~ '(hash|secret|password|token)|(^|_)(api|private|signing)_key$|(^|_)(pin|otp|credential)s?(_|$)'
                        AND a.atttypid NOT IN ('timestamptz'::regtype, 'timestamp'::regtype, 'date'::regtype, 'boolean'::regtype))
                       OR a.attname ~ '(^|_)(lat|latitude|lng|lon|longitude|accuracy)(_|$)'
                       OR a.atttypid = 'bytea'::regtype)
                UNION ALL
                SELECT a.attname::text FROM pg_attribute a
                JOIN history_excluded_columns h ON h.table_name = t.relname AND h.attnum = a.attnum
                WHERE a.attrelid = t.oid AND a.attnum > 0 AND NOT a.attisdropped
            ) u WHERE x <> '' ORDER BY x), ',');

        INSERT INTO history_excluded_columns (table_name, attnum)
        SELECT t.relname, a.attnum FROM pg_attribute a
        WHERE a.attrelid = t.oid AND a.attnum > 0 AND NOT a.attisdropped
          AND a.attname = ANY (string_to_array(want, ','))
        ON CONFLICT DO NOTHING;

        IF args IS NULL OR have IS DISTINCT FROM want THEN
            PERFORM track_entity(t.oid::regclass, entity, want);
        END IF;
    END LOOP;
END;
$$;
REVOKE ALL ON FUNCTION track_tenant_tables() FROM PUBLIC;

-- AFTER ROW trigger function for the tables in history_field_only_tables.
-- Arguments: entity name and the column that holds the record id. The entry
-- carries the names of the fields that changed and no state: before and after
-- stay NULL, so no reader of the history can return a value, for any role.
-- A new or deleted row names the fields that hold a value and every flag. Request context and
-- channel as in record_entity_change().
CREATE OR REPLACE FUNCTION record_entity_field_names() RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    entity_name TEXT := TG_ARGV[0];
    id_column   TEXT := TG_ARGV[1];
    skipped     TEXT[] := ARRAY['tenant_id', 'employee_id', 'updated_at'];
    old_state   JSONB := CASE WHEN TG_OP <> 'INSERT' THEN to_jsonb(OLD) - skipped END;
    new_state   JSONB := CASE WHEN TG_OP <> 'DELETE' THEN to_jsonb(NEW) - skipped END;
    row_id      UUID := (to_jsonb(CASE WHEN TG_OP = 'DELETE' THEN OLD ELSE NEW END) ->> id_column)::uuid;
    tenant      UUID := (to_jsonb(CASE WHEN TG_OP = 'DELETE' THEN OLD ELSE NEW END) ->> 'tenant_id')::uuid;
    changed     TEXT[];
    next_ver    INTEGER;
    actor       UUID := nullif(current_setting('app.user_id', true), '')::uuid;
    chan        TEXT := nullif(current_setting('app.channel', true), '');
BEGIN
    IF TG_OP = 'DELETE' AND NOT EXISTS (SELECT 1 FROM tenants WHERE id = tenant) THEN
        RETURN NULL;
    END IF;

    -- An empty value is a column at its default: '', NULL or {}. A flag is never
    -- empty: naming it only when it is true would give away its value, and so
    -- would naming the degree of disability, which exists only for a true flag.
    SELECT array_agg(k ORDER BY k) INTO changed
    FROM jsonb_object_keys(coalesce(new_state, old_state)) k
    WHERE CASE TG_OP
        WHEN 'UPDATE' THEN new_state -> k IS DISTINCT FROM old_state -> k
        ELSE k = 'disability_degree'
            OR jsonb_typeof(coalesce(new_state, old_state) -> k) = 'boolean'
            OR coalesce(new_state, old_state) -> k NOT IN ('""'::jsonb, 'null'::jsonb, '{}'::jsonb)
    END;
    IF changed IS NULL THEN
        RETURN NULL;
    END IF;

    IF chan IS NULL THEN
        IF session_user = 'matthias_app' THEN
            RAISE EXCEPTION 'change of % without app.channel: set the actor with db.WithActor', TG_TABLE_NAME
                USING ERRCODE = '55000';
        END IF;
        chan := 'system';
    END IF;

    INSERT INTO entity_versions AS v (tenant_id, entity, entity_id, last_version)
    VALUES (tenant, entity_name, row_id, 1)
    ON CONFLICT (tenant_id, entity, entity_id) DO UPDATE SET last_version = v.last_version + 1
    RETURNING v.last_version INTO next_ver;

    INSERT INTO entity_changes (tenant_id, entity, entity_id, version, op, before, after, changed_fields,
                                actor_user_id, actor_name, api_key_id, channel, request_id)
    VALUES (tenant, entity_name, row_id, next_ver,
            CASE TG_OP WHEN 'INSERT' THEN 'create' WHEN 'UPDATE' THEN 'update' ELSE 'delete' END, NULL, NULL, changed,
            actor,
            coalesce((SELECT name FROM users WHERE id = actor), nullif(current_setting('app.job', true), '')),
            nullif(current_setting('app.api_key_id', true), '')::uuid,
            chan,
            nullif(current_setting('app.request_id', true), ''));
    RETURN NULL;
END;
$$;
REVOKE ALL ON FUNCTION record_entity_field_names() FROM PUBLIC;

CREATE TABLE employee_personnel (
    employee_id               UUID PRIMARY KEY,
    tenant_id                 UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    birth_name                TEXT NOT NULL DEFAULT '',
    gender                    TEXT NOT NULL DEFAULT '' CHECK (gender IN ('', 'weiblich', 'maennlich', 'divers', 'ohne_angabe')),
    marital_status            TEXT NOT NULL DEFAULT '' CHECK (marital_status IN
        ('', 'ledig', 'verheiratet', 'eingetragene_partnerschaft', 'geschieden', 'verwitwet', 'ohne_angabe')),
    birth_date                DATE,
    birth_place               TEXT NOT NULL DEFAULT '',
    nationality               TEXT NOT NULL DEFAULT '',
    street                    TEXT NOT NULL DEFAULT '',
    zip                       TEXT NOT NULL DEFAULT '',
    city                      TEXT NOT NULL DEFAULT '',
    private_phone             TEXT NOT NULL DEFAULT '',
    private_email             TEXT NOT NULL DEFAULT '',
    emergency_contact         JSONB NOT NULL DEFAULT '{}',
    severely_disabled         BOOLEAN NOT NULL DEFAULT false,
    disability_degree         SMALLINT CHECK (disability_degree BETWEEN 20 AND 100 AND disability_degree % 10 = 0),
    previously_employed       BOOLEAN NOT NULL DEFAULT false,
    previous_employment_until DATE,
    health_insurance          TEXT NOT NULL DEFAULT '',
    social_security_number    TEXT NOT NULL DEFAULT '',
    tax_id                    TEXT NOT NULL DEFAULT '',
    iban                      TEXT NOT NULL DEFAULT '',
    account_holder            TEXT NOT NULL DEFAULT '',
    other_minijob             BOOLEAN NOT NULL DEFAULT false,
    pension_insurance_waiver  BOOLEAN NOT NULL DEFAULT false,
    updated_at                TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT employee_personnel_degree_check CHECK (severely_disabled OR disability_degree IS NULL),
    CONSTRAINT employee_personnel_employee_fk FOREIGN KEY (tenant_id, employee_id)
        REFERENCES employees (tenant_id, id) ON DELETE CASCADE
);

GRANT SELECT, INSERT, UPDATE, DELETE ON employee_personnel TO matthias_app;

ALTER TABLE employee_personnel ENABLE ROW LEVEL SECURITY;
ALTER TABLE employee_personnel FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON employee_personnel;
CREATE POLICY tenant_isolation ON employee_personnel
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

CREATE TRIGGER entity_change AFTER INSERT OR UPDATE OR DELETE ON employee_personnel
    FOR EACH ROW EXECUTE FUNCTION record_entity_field_names('employee_personnel', 'employee_id');

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- personnel record; otherwise unchanged from 064_wages_contract_end_relief.sql.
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
        WHEN 'employee_personnel' THEN EXISTS (SELECT 1 FROM employee_personnel r WHERE r.tenant_id = p_tenant AND r.employee_id = i.id
                                               AND NOT person_erased(p_tenant, NULL, r.employee_id))
        ELSE true
    END;
    IF live > 0 THEN
        RAISE EXCEPTION 'the history of a record that is still live cannot be erased' USING ERRCODE = '42501';
    END IF;
END;
$$;

