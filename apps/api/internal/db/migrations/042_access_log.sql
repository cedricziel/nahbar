-- Access log (openspec change "implizite-protokollierung").
--
-- One row per request to the API and per tool call: who asked, through which
-- channel, which route and which ids, and how it ended. It holds no query
-- string, no search term, no body and no name. Rows are written by a buffered
-- writer outside the request transaction, so refused and rolled-back requests
-- stay on record.
--
-- The application role may insert and, through access_log_visible, read the rows
-- of its tenant; it can neither change nor delete them. COPY, which the writer
-- uses, does not work on tables with row-level security, so the tenant filter
-- lives in the view. Partitions are monthly and dropped whole, ten years after
-- their month ended, by drop_expired_access_log().

INSERT INTO history_exempt_tables (table_name, reason)
VALUES ('access_log', 'the access log itself, append-only with its own retention')
ON CONFLICT (table_name) DO NOTHING;

CREATE TABLE IF NOT EXISTS access_log (
    id          UUID NOT NULL DEFAULT gen_random_uuid(),
    at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    tenant_id   UUID REFERENCES tenants(id) ON DELETE CASCADE,
    user_id     UUID,
    api_key_id  UUID,
    role        TEXT,
    channel     TEXT NOT NULL CHECK (channel IN ('app', 'api', 'mcp', 'assistant', 'system', 'public')),
    method      TEXT NOT NULL,
    route       TEXT NOT NULL,
    entity      TEXT NOT NULL DEFAULT '',
    entity_ids  UUID[] NOT NULL DEFAULT '{}',
    tool        TEXT,
    status      INTEGER NOT NULL,
    duration_ms INTEGER NOT NULL,
    request_id  TEXT,
    client_ip   TEXT
) PARTITION BY RANGE (at);

CREATE INDEX IF NOT EXISTS access_log_tenant_at_idx ON access_log (tenant_id, at DESC);
CREATE INDEX IF NOT EXISTS access_log_entity_ids_idx ON access_log USING gin (entity_ids);

REVOKE ALL ON access_log FROM PUBLIC;
GRANT INSERT ON access_log TO matthias_app;

CREATE OR REPLACE VIEW access_log_visible WITH (security_barrier = true) AS
    SELECT * FROM access_log
    WHERE tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid;
REVOKE ALL ON access_log_visible FROM PUBLIC;
GRANT SELECT ON access_log_visible TO matthias_app;

-- Creates the partitions of the current and the next month (UTC). Safe to call
-- again and from several processes at once.
CREATE OR REPLACE FUNCTION ensure_access_log_partitions() RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    month   DATE;
    created INTEGER := 0;
    part    TEXT;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext('access_log_partitions'));
    FOR month IN
        SELECT (date_trunc('month', now() AT TIME ZONE 'UTC') + make_interval(months => i))::date
        FROM generate_series(0, 1) i
    LOOP
        part := 'access_log_' || to_char(month, 'YYYYMM');
        IF to_regclass(format('public.%I', part)) IS NULL THEN
            EXECUTE format('CREATE TABLE public.%I PARTITION OF public.access_log FOR VALUES FROM (%L) TO (%L)',
                part, month::timestamp AT TIME ZONE 'UTC', (month + interval '1 month')::timestamp AT TIME ZONE 'UTC');
            created := created + 1;
        END IF;
    END LOOP;
    RETURN created;
END;
$$;
REVOKE ALL ON FUNCTION ensure_access_log_partitions() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION ensure_access_log_partitions() TO matthias_app;

-- Drops the monthly partitions that ended more than ten years ago and returns
-- how many. It takes no argument, so no caller can drop younger data.
CREATE OR REPLACE FUNCTION drop_expired_access_log() RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    part    TEXT;
    dropped INTEGER := 0;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext('access_log_partitions'));
    FOR part IN
        SELECT c.relname::text
        FROM pg_inherits i JOIN pg_class c ON c.oid = i.inhrelid
        WHERE i.inhparent = 'public.access_log'::regclass AND c.relname ~ '^access_log_[0-9]{6}$'
    LOOP
        IF to_date(substr(part, 12), 'YYYYMM') + interval '1 month' <= (now() AT TIME ZONE 'UTC') - interval '10 years' THEN
            EXECUTE format('DROP TABLE public.%I', part);
            dropped := dropped + 1;
        END IF;
    END LOOP;
    RETURN dropped;
END;
$$;
REVOKE ALL ON FUNCTION drop_expired_access_log() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION drop_expired_access_log() TO matthias_app;

SELECT ensure_access_log_partitions();
