-- Retention of the change history. The application role may not delete or
-- update history rows, so the retention job calls these functions instead. They
-- run as the owner and work only for the tenant the transaction is set to.

-- A trip label generalised the way the retention job does it: the employee's
-- home address becomes "Wohnung", the tenant's office "Büro", any other
-- address, which can only be a client, "Kunde". Empty and generic labels stay.
CREATE OR REPLACE FUNCTION general_trip_label(p_label TEXT, p_home TEXT, p_office TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE
AS $$
    SELECT CASE
        WHEN p_label IS NULL THEN NULL
        WHEN p_label = ANY (ARRAY['', 'Wohnung', 'Büro', 'Kunde']) THEN p_label
        WHEN p_label = COALESCE(NULLIF(p_home, ''), 'Wohnort') THEN 'Wohnung'
        WHEN p_label = COALESCE(NULLIF(p_office, ''), 'Büro') THEN 'Büro'
        ELSE 'Kunde'
    END
$$;

CREATE OR REPLACE FUNCTION general_trip_state(p_state JSONB, p_home TEXT, p_office TEXT) RETURNS JSONB
LANGUAGE sql IMMUTABLE
AS $$
    SELECT CASE WHEN p_state IS NULL THEN NULL ELSE
        jsonb_set(
            jsonb_set(p_state, '{from_label}', to_jsonb(general_trip_label(p_state ->> 'from_label', p_home, p_office))),
            '{to_label}', to_jsonb(general_trip_label(p_state ->> 'to_label', p_home, p_office)))
    END
$$;

CREATE OR REPLACE FUNCTION assert_current_tenant(p_tenant UUID) RETURNS VOID
LANGUAGE plpgsql
AS $$
BEGIN
    IF p_tenant IS DISTINCT FROM nullif(current_setting('app.tenant_id', true), '')::uuid THEN
        RAISE EXCEPTION 'tenant does not match the transaction context' USING ERRCODE = '42501';
    END IF;
END;
$$;

-- Deletes history of the tenant older than the cutoff, which must be at least
-- ten years back (a day of slack covers clock differences between hosts).
CREATE OR REPLACE FUNCTION purge_expired_history(p_tenant UUID, p_cutoff TIMESTAMPTZ)
RETURNS TABLE (changes BIGINT, events BIGINT)
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    PERFORM assert_current_tenant(p_tenant);
    IF p_cutoff > now() - interval '10 years' + interval '1 day' THEN
        RAISE EXCEPTION 'change history is kept for ten years' USING ERRCODE = '42501';
    END IF;
    RETURN QUERY
    WITH c AS (DELETE FROM entity_changes WHERE tenant_id = p_tenant AND created_at < p_cutoff RETURNING 1),
         a AS (DELETE FROM audit_log WHERE tenant_id = p_tenant AND created_at < p_cutoff RETURNING 1)
    SELECT (SELECT count(*) FROM c), (SELECT count(*) FROM a);
END;
$$;

-- Generalises the labels in every history entry of the given trips, including
-- the entry the generalisation itself just wrote. Returns the entries changed.
CREATE OR REPLACE FUNCTION redact_trip_labels_in_history(p_tenant UUID, p_trips UUID[]) RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    redacted BIGINT;
BEGIN
    PERFORM assert_current_tenant(p_tenant);
    WITH u AS (
        UPDATE entity_changes c
        SET before = general_trip_state(c.before, e.home_address, tn.office_address),
            after = general_trip_state(c.after, e.home_address, tn.office_address)
        FROM trips t
        JOIN employees e ON e.id = t.employee_id
        JOIN tenants tn ON tn.id = t.tenant_id
        WHERE c.tenant_id = p_tenant AND c.entity = 'trip' AND c.entity_id = t.id
          AND t.tenant_id = p_tenant AND t.id = ANY (p_trips)
        RETURNING 1)
    SELECT count(*) INTO redacted FROM u;
    RETURN redacted;
END;
$$;

-- Data subject rights: the history must not outlive the data of its record.
--
-- The functions below change history, so they refuse anything but the history
-- of a record that is gone or that an erasure has already reached: a client or
-- employee with archived_at, care_records_erased_at or anonymized_at set, a
-- login that erase_logins pseudonymised, and rows that belong to such a person.
-- They run after the step they belong to, never before it.

-- Whether a client or employee has been archived, had its care records erased
-- or been anonymised.
CREATE OR REPLACE FUNCTION person_erased(p_tenant UUID, p_client UUID, p_employee UUID) RETURNS BOOLEAN
LANGUAGE sql STABLE
SET search_path = public, pg_temp
AS $$
    SELECT EXISTS (SELECT 1 FROM clients c WHERE c.tenant_id = p_tenant AND c.id = p_client
                   AND (c.archived_at IS NOT NULL OR c.care_records_erased_at IS NOT NULL OR c.anonymized_at IS NOT NULL))
        OR EXISTS (SELECT 1 FROM employees e WHERE e.tenant_id = p_tenant AND e.id = p_employee
                   AND (e.archived_at IS NOT NULL OR e.anonymized_at IS NOT NULL))
$$;

-- Raises unless every given record of the entity is gone or erased. An entity
-- this does not know counts as live.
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
        WHEN 'absence' THEN EXISTS (SELECT 1 FROM absences r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                    AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'trip' THEN EXISTS (SELECT 1 FROM trips r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                 AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'travel_statement' THEN EXISTS (SELECT 1 FROM travel_statements r WHERE r.tenant_id = p_tenant AND r.id = i.id
                                             AND NOT person_erased(p_tenant, NULL, r.employee_id))
        WHEN 'invoice' THEN EXISTS (SELECT 1 FROM invoices r WHERE r.tenant_id = p_tenant AND r.id = i.id)
        WHEN 'invoice_line' THEN EXISTS (SELECT 1 FROM invoice_lines r WHERE r.tenant_id = p_tenant AND r.id = i.id)
        ELSE true
    END;
    IF live > 0 THEN
        RAISE EXCEPTION 'the history of a record that is still live cannot be erased' USING ERRCODE = '42501';
    END IF;
END;
$$;

-- Deletes every history entry of the given records. The version counters stay,
-- so a record never gets a version twice. Returns the entries deleted.
CREATE OR REPLACE FUNCTION delete_entity_history(p_tenant UUID, p_entity TEXT, p_ids UUID[]) RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    removed BIGINT;
BEGIN
    PERFORM assert_current_tenant(p_tenant);
    PERFORM assert_history_erasable(p_tenant, p_entity, p_ids);
    WITH d AS (
        DELETE FROM entity_changes WHERE tenant_id = p_tenant AND entity = p_entity AND entity_id = ANY (p_ids)
        RETURNING 1)
    SELECT count(*) INTO removed FROM d;
    RETURN removed;
END;
$$;

-- A state with the given fields set to null. Fields it does not have stay absent.
CREATE OR REPLACE FUNCTION null_state_fields(p_state JSONB, p_fields TEXT[]) RETURNS JSONB
LANGUAGE sql IMMUTABLE
AS $$
    SELECT CASE WHEN p_state IS NULL THEN NULL ELSE
        (SELECT coalesce(jsonb_object_agg(k, CASE WHEN k = ANY (p_fields) THEN 'null'::jsonb ELSE v END), '{}'::jsonb)
         FROM jsonb_each(p_state) AS e(k, v))
    END
$$;

-- Sets the given fields to null in every history entry of the given records,
-- including entries written earlier in the calling transaction, so the entry an
-- anonymising UPDATE produced is covered when this runs after it. Returns the
-- entries changed.
CREATE OR REPLACE FUNCTION scrub_entity_history(p_tenant UUID, p_entity TEXT, p_ids UUID[], p_fields TEXT[]) RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    scrubbed BIGINT;
BEGIN
    PERFORM assert_current_tenant(p_tenant);
    PERFORM assert_history_erasable(p_tenant, p_entity, p_ids);
    WITH u AS (
        UPDATE entity_changes
        SET before = null_state_fields(before, p_fields), after = null_state_fields(after, p_fields)
        WHERE tenant_id = p_tenant AND entity = p_entity AND entity_id = ANY (p_ids)
          AND (before ?| p_fields OR after ?| p_fields)
        RETURNING 1)
    SELECT count(*) INTO scrubbed FROM u;
    RETURN scrubbed;
END;
$$;

-- Replaces the name that the history keeps as the actor of the given logins
-- with the pseudonym erase_logins gave them. Returns the entries changed.
CREATE OR REPLACE FUNCTION pseudonymize_history_actors(p_tenant UUID, p_users UUID[]) RETURNS BIGINT
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    renamed BIGINT;
BEGIN
    PERFORM assert_current_tenant(p_tenant);
    PERFORM assert_history_erasable(p_tenant, 'user', p_users);
    WITH u AS (
        UPDATE entity_changes c SET actor_name = l.name
        FROM users l
        WHERE c.tenant_id = p_tenant AND l.tenant_id = p_tenant AND l.id = c.actor_user_id
          AND c.actor_user_id = ANY (p_users) AND c.actor_name IS DISTINCT FROM l.name
        RETURNING 1)
    SELECT count(*) INTO renamed FROM u;
    RETURN renamed;
END;
$$;

REVOKE ALL ON FUNCTION assert_current_tenant(UUID) FROM PUBLIC;
REVOKE ALL ON FUNCTION delete_entity_history(UUID, TEXT, UUID[]) FROM PUBLIC;
REVOKE ALL ON FUNCTION scrub_entity_history(UUID, TEXT, UUID[], TEXT[]) FROM PUBLIC;
REVOKE ALL ON FUNCTION pseudonymize_history_actors(UUID, UUID[]) FROM PUBLIC;
REVOKE ALL ON FUNCTION person_erased(UUID, UUID, UUID) FROM PUBLIC;
REVOKE ALL ON FUNCTION assert_history_erasable(UUID, TEXT, UUID[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION delete_entity_history(UUID, TEXT, UUID[]) TO matthias_app;
GRANT EXECUTE ON FUNCTION scrub_entity_history(UUID, TEXT, UUID[], TEXT[]) TO matthias_app;
GRANT EXECUTE ON FUNCTION pseudonymize_history_actors(UUID, UUID[]) TO matthias_app;

REVOKE ALL ON FUNCTION purge_expired_history(UUID, TIMESTAMPTZ) FROM PUBLIC;
REVOKE ALL ON FUNCTION redact_trip_labels_in_history(UUID, UUID[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION general_trip_label(TEXT, TEXT, TEXT) TO matthias_app;
GRANT EXECUTE ON FUNCTION purge_expired_history(UUID, TIMESTAMPTZ) TO matthias_app;
GRANT EXECUTE ON FUNCTION redact_trip_labels_in_history(UUID, UUID[]) TO matthias_app;
