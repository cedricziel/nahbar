-- A series follows a pattern: weekly (every Nth week on one or more weekdays),
-- daily (every Nth day, workdays, Sundays and holidays, weekend and holidays)
-- or monthly (the 1st to 4th or the last weekday of a month). "Nicht an
-- Feiertagen" skips the statutory holidays of North Rhine-Westphalia.
--
-- weekday stays the first weekday of a weekly pattern (and the weekday of a
-- monthly one) so readers that only know the old column lose nothing; a daily
-- pattern keeps the weekday of its first day.
ALTER TABLE assignments
    ADD COLUMN pattern       TEXT    NOT NULL DEFAULT 'weekly',
    ADD COLUMN weekdays      SMALLINT[],
    ADD COLUMN daily_kind    TEXT,
    ADD COLUMN interval_days SMALLINT,
    ADD COLUMN month_ordinal SMALLINT,
    ADD COLUMN skip_holidays BOOLEAN NOT NULL DEFAULT false;

-- Existing series become weekly on their one weekday. The backfill is not a
-- change anybody made, so it stays out of the change history.
ALTER TABLE assignments DISABLE TRIGGER entity_change;
UPDATE assignments SET weekdays = ARRAY[weekday::smallint];
ALTER TABLE assignments ENABLE TRIGGER entity_change;

-- Every Nth week, N up to 12; the start week is kept from N = 2 on.
ALTER TABLE assignments
    DROP CONSTRAINT assignments_anchor_check,
    DROP CONSTRAINT assignments_interval_weeks_check,
    ADD CONSTRAINT assignments_interval_weeks_check CHECK (interval_weeks BETWEEN 1 AND 12),
    ADD CONSTRAINT assignments_anchor_check CHECK (
        (interval_weeks = 1 AND anchor_week IS NULL)
        OR (interval_weeks > 1 AND anchor_week IS NOT NULL AND EXTRACT(ISODOW FROM anchor_week) = 1));

-- A NULL inside the expression must refuse the row, not let it through.
ALTER TABLE assignments ADD CONSTRAINT assignments_pattern_check CHECK (COALESCE(
    (pattern = 'weekly'
        AND weekdays IS NOT NULL AND cardinality(weekdays) BETWEEN 1 AND 7
        AND weekdays <@ ARRAY[1, 2, 3, 4, 5, 6, 7]::smallint[]
        AND daily_kind IS NULL AND interval_days IS NULL AND month_ordinal IS NULL)
    OR (pattern = 'daily'
        AND weekdays IS NULL AND month_ordinal IS NULL AND interval_weeks = 1
        AND daily_kind IN ('every_n', 'workdays', 'sundays_holidays', 'weekend_holidays')
        AND (daily_kind = 'every_n') = (interval_days IS NOT NULL)
        AND (interval_days IS NULL OR interval_days BETWEEN 1 AND 31)
        AND NOT (skip_holidays AND daily_kind IN ('sundays_holidays', 'weekend_holidays')))
    OR (pattern = 'monthly'
        AND weekdays IS NULL AND daily_kind IS NULL AND interval_days IS NULL AND interval_weeks = 1
        AND month_ordinal IN (1, 2, 3, 4, -1)),
    false));

-- Writers that only know weekday (an older release running while the new one
-- starts, scripts) keep working: a weekly series without weekdays gets its
-- weekday, and moving a one-day series moves its weekdays with it.
CREATE FUNCTION assignments_sync_weekdays() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.pattern = 'weekly' THEN
        IF NEW.weekdays IS NULL
           OR (TG_OP = 'UPDATE' AND NEW.weekdays = OLD.weekdays AND NEW.weekday <> OLD.weekday
               AND cardinality(NEW.weekdays) = 1) THEN
            NEW.weekdays := ARRAY[NEW.weekday::smallint];
        END IF;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER assignments_sync_weekdays BEFORE INSERT OR UPDATE ON assignments
    FOR EACH ROW EXECUTE FUNCTION assignments_sync_weekdays();
