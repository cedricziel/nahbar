-- Availability and planning limits per carer for the planning board
-- (auslastungsplanung): weekdays on which she is not available (1 = Monday to
-- 7 = Sunday, as care_weekdays), a short planning note and optional maximum
-- weekly hours.
ALTER TABLE employees
    ADD COLUMN IF NOT EXISTS unavailable_weekdays SMALLINT[] NOT NULL DEFAULT '{}'
        CHECK (unavailable_weekdays <@ ARRAY[1,2,3,4,5,6,7]::SMALLINT[]),
    ADD COLUMN IF NOT EXISTS planning_note TEXT NOT NULL DEFAULT ''
        CHECK (length(planning_note) <= 80),
    ADD COLUMN IF NOT EXISTS max_weekly_hours NUMERIC(5,2)
        CHECK (max_weekly_hours IS NULL OR max_weekly_hours > 0);
