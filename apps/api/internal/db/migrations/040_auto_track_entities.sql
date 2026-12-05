-- Automatic change history for new tables (openspec change "implizite-protokollierung").
--
-- A table with tenant_id is tracked from the moment it exists: an event trigger
-- puts record_entity_change() on it after every CREATE TABLE, CREATE TABLE AS,
-- SELECT INTO and ALTER TABLE, so a migration no longer has to call
-- track_entity().
--
-- Columns that hold a secret or a location, and columns that hold file contents
-- (bytea), stay out of the history, also when they are added later:
--   secrets   hash, secret, password, token anywhere in the name; api_key,
--             private_key, signing_key; pin, otp, credential(s) as a word
--   location  lat, latitude, lng, lon, longitude, accuracy as a word
-- A bare "key" is not matched: it is a sort or lookup key as often as a secret.
-- A date, timestamp or flag cannot hold a secret, so a column such as
-- password_changed_at stays in the history.
--
-- A column that was excluded stays excluded, also when it is renamed to a name
-- that matches nothing: history_excluded_columns remembers it by its position in
-- the table. To bring one back on purpose, as the owner, delete its row there and
-- set the trigger without it, e.g.
--   DELETE FROM history_excluded_columns WHERE table_name = 't';
--   SELECT track_entity('t', 'entity_name', 'the,columns,that,stay,out');
--
-- A table is left alone only if history_exempt_tables lists it with a reason. An
-- explicit track_entity() call still works; its entity name and excluded columns
-- are kept and only extended.
--
-- Event triggers need a superuser. The migration stops with a message instead of
-- leaving the database without the safety net.

DO $$
BEGIN
    IF NOT (SELECT rolsuper FROM pg_roles WHERE rolname = current_user) THEN
        RAISE EXCEPTION 'migration 040 creates an event trigger and needs a superuser, but % is none; run it as the owner that created the database (POSTGRES_USER)', current_user
            USING ERRCODE = '42501';
    END IF;
END
$$;

CREATE TABLE IF NOT EXISTS history_exempt_tables (
    table_name TEXT PRIMARY KEY,
    reason     TEXT NOT NULL CHECK (btrim(reason) <> '')
);
-- Read and written by the owner only; the application never needs it.

-- The columns that were excluded, by position, so a rename cannot bring one back.
CREATE TABLE IF NOT EXISTS history_excluded_columns (
    table_name TEXT     NOT NULL,
    attnum     SMALLINT NOT NULL,
    PRIMARY KEY (table_name, attnum)
);

INSERT INTO history_exempt_tables (table_name, reason) VALUES
    ('audit_log',                 'business-event log with its own sequence'),
    ('entity_changes',            'the history itself'),
    ('entity_versions',           'version counters of the history'),
    ('idempotency_keys',          'technical replay cache without business value'),
    ('assistant_pending_actions', 'transient confirmation state'),
    ('password_tokens',           'one-time secrets'),
    ('webhook_deliveries',        'technical delivery log, deleted after 30 days'),
    ('oauth_codes',               'one-time secrets'),
    ('oauth_tokens',              'short-lived secrets')
ON CONFLICT (table_name) DO NOTHING;

-- Puts record_entity_change() on every table of the public schema that has
-- tenant_id and is not exempt. Safe to call again; a table whose trigger already
-- has the right entity name and exclusions is not touched.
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

CREATE OR REPLACE FUNCTION auto_track_entities() RETURNS event_trigger
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    PERFORM track_tenant_tables();
END;
$$;

DROP EVENT TRIGGER IF EXISTS auto_track_entities;
CREATE EVENT TRIGGER auto_track_entities ON ddl_command_end
    WHEN TAG IN ('CREATE TABLE', 'CREATE TABLE AS', 'SELECT INTO', 'ALTER TABLE')
    EXECUTE FUNCTION auto_track_entities();

-- Tables that exist already: nothing changes unless one lacks tracking or a
-- sensitive column in its exclusions.
SELECT track_tenant_tables();
