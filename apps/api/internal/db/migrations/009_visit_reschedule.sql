-- A single visit can be moved away from the slot its series prescribes.
-- `rescheduled_from` keeps the day the series planned it for, so the week view
-- still files the visit under its series and visit generation does not plant
-- a second visit on the vacated day.
ALTER TABLE visits ADD COLUMN IF NOT EXISTS rescheduled_from DATE;
