-- Every change by the application names its channel (openspec change
-- "implizite-protokollierung").
--
-- record_entity_change() reads app.channel. A session of the application role
-- that has not set it cannot change a tracked row: the trigger refuses, so the
-- statement fails and nothing is committed. Sessions with owner rights
-- (migrations, tests, manual repairs) keep the channel "system", because they
-- can bypass the application's rules anyway. When no person acts, app.job names
-- the job that did, for example "Aufbewahrung"; the history shows it as the actor.
--
-- db.WithActor sets app.tenant_id, app.channel, app.user_id, app.api_key_id,
-- app.request_id and app.job for the transaction.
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
    chan        TEXT := nullif(current_setting('app.channel', true), '');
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
            CASE TG_OP WHEN 'INSERT' THEN 'create' WHEN 'UPDATE' THEN 'update' ELSE 'delete' END, old_state, new_state, changed,
            actor,
            coalesce((SELECT name FROM users WHERE id = actor), nullif(current_setting('app.job', true), '')),
            nullif(current_setting('app.api_key_id', true), '')::uuid,
            chan,
            nullif(current_setting('app.request_id', true), ''));
    RETURN NULL;
END;
$$;
