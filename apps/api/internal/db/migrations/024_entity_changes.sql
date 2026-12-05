-- Change history (openspec change "aenderungsprotokoll").
--
-- entity_changes records every create, update and delete of a tracked row with
-- its state before and after, written by an AFTER ROW trigger in the same
-- transaction as the change. audit_log keeps the business events with their
-- reasons. Both draw seq from change_seq and carry the id of their transaction,
-- so a reader can order them and group an event with the changes it caused.
--
-- Reading for downstream consumers (webhooks): seq does not follow commit
-- order. Process only rows whose tx_id < pg_snapshot_xmin(pg_current_snapshot())
-- and remember the last seq handled.
--
-- Tracking a table: a migration that adds a table with tenant_id MUST call
--   SELECT track_entity('<table>', '<entity name>', '<comma separated excluded columns>');
-- or the coverage test (TestEveryTenantTableIsTrackedOrExempt) fails. Excluded
-- columns never enter the history; an update that touches only excluded
-- columns, or no value at all, records nothing. Exclude secrets, hashes, file
-- contents and geodata.

CREATE SEQUENCE IF NOT EXISTS change_seq;

CREATE TABLE IF NOT EXISTS entity_changes (
    seq            BIGINT PRIMARY KEY DEFAULT nextval('change_seq'),
    tx_id          xid8 NOT NULL DEFAULT pg_current_xact_id(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    entity         TEXT NOT NULL,
    entity_id      UUID NOT NULL,
    version        INTEGER NOT NULL,
    op             TEXT NOT NULL CHECK (op IN ('create', 'update', 'delete')),
    before         JSONB,
    after          JSONB,
    changed_fields TEXT[] NOT NULL DEFAULT '{}',
    actor_user_id  UUID,
    actor_name     TEXT,
    api_key_id     UUID,
    channel        TEXT NOT NULL CHECK (channel IN ('app', 'api', 'mcp', 'assistant', 'system', 'public')),
    request_id     TEXT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- The version counter lives apart from the history, so retention can delete every
-- entry of an entity without the next change starting at 1 again. It holds no
-- personal data and is never deleted, except with its tenant.
CREATE TABLE IF NOT EXISTS entity_versions (
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    entity       TEXT NOT NULL,
    entity_id    UUID NOT NULL,
    last_version INTEGER NOT NULL,
    PRIMARY KEY (tenant_id, entity, entity_id)
);
-- Only the trigger, running as the owner, touches the counters. RLS without a
-- policy keeps the application role out even if a grant is added by mistake.
ALTER TABLE entity_versions ENABLE ROW LEVEL SECURITY;
-- Counters for entries that exist already, so running this file again is safe.
INSERT INTO entity_versions (tenant_id, entity, entity_id, last_version)
SELECT tenant_id, entity, entity_id, max(version) FROM entity_changes GROUP BY tenant_id, entity, entity_id
ON CONFLICT (tenant_id, entity, entity_id) DO UPDATE SET last_version = GREATEST(entity_versions.last_version, EXCLUDED.last_version);

-- Two changes of one entity serialise on its counter row; this index fails a
-- remaining collision instead of issuing a version twice.
CREATE UNIQUE INDEX IF NOT EXISTS entity_changes_version_idx ON entity_changes (tenant_id, entity, entity_id, version);
CREATE INDEX IF NOT EXISTS entity_changes_tenant_seq_idx ON entity_changes (tenant_id, seq DESC);
CREATE INDEX IF NOT EXISTS entity_changes_tx_idx ON entity_changes (tx_id);
CREATE INDEX IF NOT EXISTS entity_changes_created_idx ON entity_changes (created_at);

-- The application reads history and can never write it; the trigger runs as the
-- owner. RLS is enabled but not forced so that the owner-run trigger and the
-- retention functions are not bound to a tenant context.
GRANT SELECT ON entity_changes TO matthias_app;
GRANT USAGE ON SEQUENCE change_seq TO matthias_app;
ALTER TABLE entity_changes ENABLE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON entity_changes;
CREATE POLICY tenant_isolation ON entity_changes FOR SELECT
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- Business events join the sequence. Rows that exist already are numbered in
-- time order and get transaction id 0, which every reader treats as committed.
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS seq BIGINT;
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS tx_id xid8 NOT NULL DEFAULT '0'::xid8;
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS channel TEXT
    CHECK (channel IN ('app', 'api', 'mcp', 'assistant', 'system', 'public'));
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS api_key_id UUID;
ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS request_id TEXT;

WITH numbered AS (
    SELECT id, nextval('change_seq') AS s
    FROM (SELECT id FROM audit_log WHERE seq IS NULL ORDER BY created_at, id) o
)
UPDATE audit_log a SET seq = numbered.s FROM numbered WHERE a.id = numbered.id;

ALTER TABLE audit_log ALTER COLUMN seq SET DEFAULT nextval('change_seq');
ALTER TABLE audit_log ALTER COLUMN seq SET NOT NULL;
ALTER TABLE audit_log ALTER COLUMN tx_id SET DEFAULT pg_current_xact_id();
-- New events take channel, key and request from the same transaction settings the
-- trigger reads, so every writer of audit_log is covered. Existing rows stay NULL.
ALTER TABLE audit_log ALTER COLUMN channel
    SET DEFAULT coalesce(nullif(current_setting('app.channel', true), ''), 'system');
ALTER TABLE audit_log ALTER COLUMN api_key_id
    SET DEFAULT nullif(current_setting('app.api_key_id', true), '')::uuid;
ALTER TABLE audit_log ALTER COLUMN request_id
    SET DEFAULT nullif(current_setting('app.request_id', true), '');
CREATE UNIQUE INDEX IF NOT EXISTS audit_log_seq_idx ON audit_log (seq);
CREATE INDEX IF NOT EXISTS audit_log_tenant_seq_idx ON audit_log (tenant_id, seq DESC);
CREATE INDEX IF NOT EXISTS audit_log_tx_idx ON audit_log (tx_id);

-- Business events are append-only for the application as well.
REVOKE UPDATE, DELETE ON audit_log FROM matthias_app;

-- AFTER ROW trigger function. Arguments: entity name, comma separated columns
-- to leave out. The request context comes from the transaction-local settings
-- app.user_id, app.api_key_id, app.channel and app.request_id that tenantTx and
-- the background jobs set; without them the change counts as a system change.
CREATE OR REPLACE FUNCTION record_entity_change() RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    entity_name TEXT := TG_ARGV[0];
    excluded    TEXT[] := string_to_array(coalesce(TG_ARGV[1], ''), ',');
    old_state   JSONB := CASE WHEN TG_OP <> 'INSERT' THEN to_jsonb(OLD) - excluded END;
    new_state   JSONB := CASE WHEN TG_OP <> 'DELETE' THEN to_jsonb(NEW) - excluded END;
    row_id      UUID := (to_jsonb(CASE WHEN TG_OP = 'DELETE' THEN OLD ELSE NEW END) ->> 'id')::uuid;
    tenant      UUID;
    changed     TEXT[];
    next_ver    INTEGER;
    actor       UUID := nullif(current_setting('app.user_id', true), '')::uuid;
BEGIN
    tenant := coalesce((coalesce(new_state, old_state) ->> 'tenant_id')::uuid, row_id);

    -- Deleting a tenant cascades through its rows; its history goes with it.
    IF TG_OP = 'DELETE' AND NOT EXISTS (SELECT 1 FROM tenants WHERE id = tenant) THEN
        RETURN NULL;
    END IF;

    -- A missing side counts as different, so create and delete list every column.
    SELECT array_agg(k ORDER BY k) INTO changed
    FROM jsonb_object_keys(coalesce(new_state, old_state)) k
    WHERE new_state -> k IS DISTINCT FROM old_state -> k;
    IF changed IS NULL THEN
        RETURN NULL;
    END IF;

    INSERT INTO entity_versions AS v (tenant_id, entity, entity_id, last_version)
    VALUES (tenant, entity_name, row_id, 1)
    ON CONFLICT (tenant_id, entity, entity_id) DO UPDATE SET last_version = v.last_version + 1
    RETURNING v.last_version INTO next_ver;

    INSERT INTO entity_changes (tenant_id, entity, entity_id, version, op, before, after, changed_fields,
                                actor_user_id, actor_name, api_key_id, channel, request_id)
    VALUES (tenant, entity_name, row_id, next_ver,
            CASE TG_OP WHEN 'INSERT' THEN 'create' WHEN 'UPDATE' THEN 'update' ELSE 'delete' END, old_state, new_state, changed,
            actor, (SELECT name FROM users WHERE id = actor),
            nullif(current_setting('app.api_key_id', true), '')::uuid,
            coalesce(nullif(current_setting('app.channel', true), ''), 'system'),
            nullif(current_setting('app.request_id', true), ''));
    RETURN NULL;
END;
$$;
REVOKE ALL ON FUNCTION record_entity_change() FROM PUBLIC;

-- Puts the trigger on a table. Safe to call again.
CREATE OR REPLACE FUNCTION track_entity(p_table REGCLASS, p_entity TEXT, p_excluded TEXT DEFAULT '') RETURNS VOID
LANGUAGE plpgsql
AS $$
BEGIN
    EXECUTE format('DROP TRIGGER IF EXISTS entity_change ON %s', p_table);
    EXECUTE format('CREATE TRIGGER entity_change AFTER INSERT OR UPDATE OR DELETE ON %s
                    FOR EACH ROW EXECUTE FUNCTION record_entity_change(%L, %L)', p_table, p_entity, p_excluded);
END;
$$;
REVOKE ALL ON FUNCTION track_entity(REGCLASS, TEXT, TEXT) FROM PUBLIC;

SELECT track_entity('tenants', 'tenant', 'office_lat,office_lng');
SELECT track_entity('users', 'user', 'password_hash,token_version');
SELECT track_entity('api_keys', 'api_key', 'key_hash,last_used_at');
SELECT track_entity('payers', 'payer');
SELECT track_entity('service_types', 'service_type');
SELECT track_entity('service_price_versions', 'service_price_version');
SELECT track_entity('employees', 'employee', 'home_lat,home_lng');
SELECT track_entity('clients', 'client', 'lat,lng');
SELECT track_entity('assignments', 'assignment');
SELECT track_entity('visits', 'visit',
    'start_lat,start_lng,start_accuracy,end_lat,end_lng,end_accuracy,signature_data');
SELECT track_entity('visit_attachments', 'visit_attachment', 'data');
SELECT track_entity('absences', 'absence');
SELECT track_entity('invoices', 'invoice');
SELECT track_entity('invoice_lines', 'invoice_line');
SELECT track_entity('dunning_entries', 'dunning_entry');
SELECT track_entity('trips', 'trip', 'from_lat,from_lng,to_lat,to_lng');
SELECT track_entity('travel_statements', 'travel_statement');
SELECT track_entity('mileage_rates', 'mileage_rate');
SELECT track_entity('client_documents', 'client_document', 'data');

-- Empties the data copies of the business events about a client or employee,
-- their series, visits, users, absences, trips and statements, except for the
-- named actions. It replaces the UPDATE the erasure ran directly, which the
-- application role may no longer do on audit_log.
CREATE OR REPLACE FUNCTION scrub_audit_log(p_employee BOOLEAN, p_id UUID, p_keep_actions TEXT[]) RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
    scrubbed BIGINT;
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'scrub_audit_log needs a tenant context' USING ERRCODE = '42501';
    END IF;
    UPDATE audit_log SET before = NULL, after = NULL
    WHERE tenant_id = v_tenant AND (before IS NOT NULL OR after IS NOT NULL)
      AND action <> ALL (p_keep_actions)
      AND (entity_id = p_id
        OR entity_id IN (SELECT id FROM assignments WHERE tenant_id = v_tenant
                         AND CASE WHEN p_employee THEN employee_id ELSE client_id END = p_id)
        OR entity_id IN (SELECT id FROM visits WHERE tenant_id = v_tenant
                         AND CASE WHEN p_employee THEN employee_id ELSE client_id END = p_id)
        OR entity_id IN (SELECT id FROM users WHERE tenant_id = v_tenant
                         AND CASE WHEN p_employee THEN employee_id ELSE client_id END = p_id)
        OR (p_employee AND entity_id IN (SELECT id FROM absences WHERE tenant_id = v_tenant AND employee_id = p_id))
        OR (p_employee AND entity_id IN (SELECT id FROM trips WHERE tenant_id = v_tenant AND employee_id = p_id))
        OR (p_employee AND entity_id IN (SELECT id FROM travel_statements WHERE tenant_id = v_tenant AND employee_id = p_id)));
    GET DIAGNOSTICS scrubbed = ROW_COUNT;
    RETURN scrubbed;
END;
$$;
REVOKE ALL ON FUNCTION scrub_audit_log(BOOLEAN, UUID, TEXT[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION scrub_audit_log(BOOLEAN, UUID, TEXT[]) TO matthias_app;

-- Redeeming a password link has no tenant transaction. It names itself as the
-- public channel and the user whose password it sets.
CREATE OR REPLACE FUNCTION redeem_password_token(p_token_hash TEXT, p_password_hash TEXT)
RETURNS TABLE (user_id UUID, tenant_id UUID)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    t password_tokens;
BEGIN
    UPDATE password_tokens pt SET used_at = now()
    WHERE pt.token_hash = p_token_hash AND pt.used_at IS NULL AND pt.expires_at > now()
      AND user_can_sign_in(pt.user_id)
    RETURNING pt.* INTO t;
    IF NOT FOUND THEN
        RETURN;
    END IF;
    PERFORM set_config('app.channel', 'public', true);
    PERFORM set_config('app.user_id', t.user_id::text, true);
    UPDATE users u SET password_hash = p_password_hash, password_changed_at = now()
    WHERE u.id = t.user_id;
    INSERT INTO audit_log (tenant_id, user_id, action, entity, entity_id, after)
    VALUES (t.tenant_id, t.user_id, 'set_password', 'user', t.user_id,
            jsonb_build_object('purpose', t.purpose));
    RETURN QUERY SELECT t.user_id, t.tenant_id;
END;
$$;

-- A SECURITY DEFINER function that leaves pg_temp off its search_path resolves
-- unqualified names in the temporary schema first, where any session may create
-- objects. The older ones get the same path as the functions above.
ALTER FUNCTION lookup_api_key(TEXT) SET search_path = public, pg_temp;
ALTER FUNCTION lookup_login(TEXT) SET search_path = public, pg_temp;
ALTER FUNCTION session_token_version(UUID, UUID) SET search_path = public, pg_temp;
ALTER FUNCTION erase_logins(UUID, UUID) SET search_path = public, pg_temp;
ALTER FUNCTION erase_visit_attachments(UUID) SET search_path = public, pg_temp;
ALTER FUNCTION erase_client_documents(UUID) SET search_path = public, pg_temp;
