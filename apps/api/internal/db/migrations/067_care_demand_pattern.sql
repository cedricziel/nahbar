-- The care demand of a client follows a pattern like a series: weekly (every
-- Nth week, 1 to 7 visits, optionally on wish days), daily, monthly, or "nach
-- Bedarf" (no planning gap). care_visits and care_interval_weeks stay the
-- visits and weeks of a weekly pattern; the new columns carry the rest, with
-- the same meaning as on assignments (migration 066), prefixed care_.
-- care_pattern NULL means no rhythm recorded.
ALTER TABLE clients
    ADD COLUMN care_pattern       TEXT,
    ADD COLUMN care_weekdays      SMALLINT[],
    ADD COLUMN care_daily_kind    TEXT,
    ADD COLUMN care_interval_days SMALLINT,
    ADD COLUMN care_month_ordinal SMALLINT,
    ADD COLUMN care_weekday       SMALLINT,
    ADD COLUMN care_skip_holidays BOOLEAN NOT NULL DEFAULT false;

-- Existing demand becomes weekly. The backfill is not a change anybody made,
-- so it stays out of the change history.
ALTER TABLE clients DISABLE TRIGGER entity_change;
UPDATE clients SET care_pattern = 'weekly' WHERE care_visits IS NOT NULL;
ALTER TABLE clients ENABLE TRIGGER entity_change;

-- A writer that knows only visits and weeks (the previous release during a
-- rolling deploy, a script) still means a weekly rhythm.
CREATE FUNCTION clients_care_pattern_default() RETURNS trigger AS $$
BEGIN
    IF NEW.care_pattern IS NULL AND NEW.care_visits IS NOT NULL AND NEW.care_interval_weeks IS NOT NULL THEN
        NEW.care_pattern := 'weekly';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER clients_care_pattern_default BEFORE INSERT OR UPDATE ON clients
    FOR EACH ROW EXECUTE FUNCTION clients_care_pattern_default();

-- Every Nth week up to 12; a 14-day demand may have more than one visit.
ALTER TABLE clients
    DROP CONSTRAINT clients_care_rhythm_check,
    DROP CONSTRAINT clients_care_interval_weeks_check,
    ADD CONSTRAINT clients_care_interval_weeks_check CHECK (care_interval_weeks BETWEEN 1 AND 12);

-- A NULL inside the expression must refuse the row, not let it through.
ALTER TABLE clients ADD CONSTRAINT clients_care_pattern_check CHECK (COALESCE(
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
    false));
