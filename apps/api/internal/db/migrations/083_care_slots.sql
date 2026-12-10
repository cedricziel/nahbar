-- Care demand slots of a client (openspec change "bedarf-einsaetze"): the care
-- demand of a client is one to four slots ("Einsatz 1" to "Einsatz 4"), each
-- with its own rhythm, duration, service type and number of carers, optionally
-- a start time or time window, and optionally a regular carer. The rhythm
-- columns keep the names and rules they had on clients (migrations 061, 063,
-- 065 and 067).
--
-- The existing demand of every client becomes "Einsatz 1" without loss; a DO
-- block compares every converted value with the old columns before they are
-- dropped and aborts the migration on any difference. The way back is the
-- nightly backup (openspec change "automatische-backups").
CREATE TABLE client_care_slots (
    id                   UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id            UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id            UUID        NOT NULL,
    position             SMALLINT    NOT NULL CHECK (position BETWEEN 1 AND 4),
    label                TEXT        NOT NULL CHECK (char_length(label) BETWEEN 1 AND 40),
    care_pattern         TEXT,
    care_visits          SMALLINT    CHECK (care_visits BETWEEN 1 AND 7),
    care_interval_weeks  SMALLINT    CHECK (care_interval_weeks BETWEEN 1 AND 12),
    care_weekdays        SMALLINT[],
    care_daily_kind      TEXT,
    care_interval_days   SMALLINT,
    care_month_ordinal   SMALLINT,
    care_weekday         SMALLINT,
    care_skip_holidays   BOOLEAN     NOT NULL DEFAULT false,
    care_minutes         SMALLINT    CHECK (care_minutes BETWEEN 15 AND 600),
    care_staff           SMALLINT    NOT NULL DEFAULT 1 CHECK (care_staff IN (1, 2)),
    care_service_type_id UUID,
    time_from            TIME,
    time_to              TIME,
    employee_id          UUID,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT client_care_slots_tenant_id_key UNIQUE (tenant_id, id),
    CONSTRAINT client_care_slots_position_key UNIQUE (client_id, position),
    CONSTRAINT client_care_slots_window_check CHECK (time_to IS NULL OR (time_from IS NOT NULL AND time_from < time_to)),
    CONSTRAINT client_care_slots_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT client_care_slots_service_type_fk FOREIGN KEY (tenant_id, care_service_type_id)
        REFERENCES service_types (tenant_id, id) ON DELETE SET NULL (care_service_type_id),
    CONSTRAINT client_care_slots_employee_fk FOREIGN KEY (tenant_id, employee_id)
        REFERENCES employees (tenant_id, id) ON DELETE SET NULL (employee_id),
    -- A NULL inside the expression must refuse the row, not let it through.
    CONSTRAINT client_care_slots_pattern_check CHECK (COALESCE(
        (care_pattern IS NULL
            AND care_visits IS NULL AND care_interval_weeks IS NULL AND care_weekdays IS NULL
            AND care_daily_kind IS NULL AND care_interval_days IS NULL AND care_month_ordinal IS NULL
            AND care_weekday IS NULL AND NOT care_skip_holidays)
        OR (care_pattern = 'weekly'
            AND care_visits IS NOT NULL AND care_interval_weeks IS NOT NULL
            AND (care_weekdays IS NULL
                 OR (cardinality(care_weekdays) = care_visits AND care_weekdays <@ ARRAY[1, 2, 3, 4, 5, 6, 7]::smallint[]))
            AND care_daily_kind IS NULL AND care_interval_days IS NULL AND care_month_ordinal IS NULL AND care_weekday IS NULL)
        OR (care_pattern = 'daily'
            AND care_visits IS NULL AND care_interval_weeks IS NULL AND care_weekdays IS NULL
            AND care_month_ordinal IS NULL AND care_weekday IS NULL
            AND care_daily_kind IN ('every_n', 'workdays', 'sundays_holidays', 'weekend_holidays')
            AND (care_daily_kind = 'every_n') = (care_interval_days IS NOT NULL)
            AND (care_interval_days IS NULL OR care_interval_days BETWEEN 1 AND 31)
            AND NOT (care_skip_holidays AND care_daily_kind IN ('sundays_holidays', 'weekend_holidays')))
        OR (care_pattern = 'monthly'
            AND care_visits IS NULL AND care_interval_weeks IS NULL AND care_weekdays IS NULL
            AND care_daily_kind IS NULL AND care_interval_days IS NULL
            AND care_month_ordinal IN (1, 2, 3, 4, -1) AND care_weekday BETWEEN 1 AND 7)
        OR (care_pattern = 'on_demand'
            AND care_visits IS NULL AND care_interval_weeks IS NULL AND care_weekdays IS NULL
            AND care_daily_kind IS NULL AND care_interval_days IS NULL AND care_month_ordinal IS NULL
            AND care_weekday IS NULL AND NOT care_skip_holidays),
        false))
);
CREATE UNIQUE INDEX client_care_slots_label_key ON client_care_slots (client_id, lower(label));
CREATE INDEX client_care_slots_employee_idx ON client_care_slots (tenant_id, employee_id) WHERE employee_id IS NOT NULL;

GRANT SELECT, INSERT, UPDATE, DELETE ON client_care_slots TO matthias_app;

ALTER TABLE client_care_slots ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_care_slots FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON client_care_slots;
CREATE POLICY tenant_isolation ON client_care_slots
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('client_care_slots', 'client_care_slot', '');

-- A series belongs to at most one slot of its client; the slot's removal only
-- loosens the link, the series keeps running. The API checks that the slot is
-- one of the series' client.
ALTER TABLE assignments ADD COLUMN care_slot_id UUID;
ALTER TABLE assignments ADD CONSTRAINT assignments_care_slot_fk FOREIGN KEY (tenant_id, care_slot_id)
    REFERENCES client_care_slots (tenant_id, id) ON DELETE SET NULL (care_slot_id);
CREATE INDEX assignments_care_slot_idx ON assignments (care_slot_id) WHERE care_slot_id IS NOT NULL;

-- Every client with at least one demand value gets "Einsatz 1" with the same
-- values; two carers alone count, one carer alone does not. The conversion is
-- not a change anybody made, so it stays out of the change history.
ALTER TABLE client_care_slots DISABLE TRIGGER entity_change;
INSERT INTO client_care_slots (tenant_id, client_id, position, label,
        care_pattern, care_visits, care_interval_weeks, care_weekdays, care_daily_kind, care_interval_days,
        care_month_ordinal, care_weekday, care_skip_holidays, care_minutes, care_staff, care_service_type_id)
SELECT tenant_id, id, 1, 'Einsatz 1',
       care_pattern, care_visits, care_interval_weeks, care_weekdays, care_daily_kind, care_interval_days,
       care_month_ordinal, care_weekday, care_skip_holidays, care_minutes, care_staff, care_service_type_id
FROM clients
WHERE care_pattern IS NOT NULL OR care_visits IS NOT NULL OR care_interval_weeks IS NOT NULL OR care_weekdays IS NOT NULL
   OR care_daily_kind IS NOT NULL OR care_interval_days IS NOT NULL OR care_month_ordinal IS NOT NULL
   OR care_weekday IS NOT NULL OR care_skip_holidays OR care_minutes IS NOT NULL OR care_staff = 2
   OR care_service_type_id IS NOT NULL;
ALTER TABLE client_care_slots ENABLE TRIGGER entity_change;

-- Stop before the columns go if any demand differs from its slot or has none.
DO $$
DECLARE
    lost BIGINT;
BEGIN
    SELECT count(*) INTO lost FROM (
        SELECT tenant_id, id, care_pattern, care_visits, care_interval_weeks, care_weekdays, care_daily_kind, care_interval_days,
               care_month_ordinal, care_weekday, care_skip_holidays, care_minutes, care_staff, care_service_type_id
        FROM clients
        WHERE care_pattern IS NOT NULL OR care_visits IS NOT NULL OR care_interval_weeks IS NOT NULL OR care_weekdays IS NOT NULL
           OR care_daily_kind IS NOT NULL OR care_interval_days IS NOT NULL OR care_month_ordinal IS NOT NULL
           OR care_weekday IS NOT NULL OR care_skip_holidays OR care_minutes IS NOT NULL OR care_staff = 2
           OR care_service_type_id IS NOT NULL
        EXCEPT
        SELECT tenant_id, client_id, care_pattern, care_visits, care_interval_weeks, care_weekdays, care_daily_kind, care_interval_days,
               care_month_ordinal, care_weekday, care_skip_holidays, care_minutes, care_staff, care_service_type_id
        FROM client_care_slots WHERE position = 1 AND label = 'Einsatz 1'
    ) x;
    IF lost > 0 THEN
        RAISE EXCEPTION 'migration 083 would lose the care demand of % clients', lost;
    END IF;
END
$$;

-- A writer of the previous release that sets only visits and weeks no longer
-- has a column to set.
DROP TRIGGER clients_care_pattern_default ON clients;
DROP FUNCTION clients_care_pattern_default();

ALTER TABLE clients
    DROP COLUMN care_pattern,
    DROP COLUMN care_visits,
    DROP COLUMN care_interval_weeks,
    DROP COLUMN care_weekdays,
    DROP COLUMN care_daily_kind,
    DROP COLUMN care_interval_days,
    DROP COLUMN care_month_ordinal,
    DROP COLUMN care_weekday,
    DROP COLUMN care_skip_holidays,
    DROP COLUMN care_minutes,
    DROP COLUMN care_staff,
    DROP COLUMN care_service_type_id;

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- slots. The function is extended in place instead of being redefined as a whole,
-- so the entities other migrations added to it stay.
DO $$
DECLARE
    def TEXT := pg_get_functiondef('assert_history_erasable(uuid, text, uuid[])'::regprocedure);
BEGIN
    IF position('client_care_slot' IN def) > 0 THEN
        RETURN;
    END IF;
    IF position('        ELSE true' IN def) = 0 THEN
        RAISE EXCEPTION 'migration 083 does not recognise assert_history_erasable';
    END IF;
    EXECUTE replace(def, '        ELSE true',
        E'        WHEN \'client_care_slot\' THEN EXISTS (SELECT 1 FROM client_care_slots r WHERE r.tenant_id = p_tenant AND r.id = i.id\n'
        || E'                                               AND NOT person_erased(p_tenant, r.client_id, NULL))\n'
        || E'        ELSE true');
END
$$;
