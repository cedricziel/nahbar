-- Unplanned visit on a public holiday (openspec change
-- feiertag-ungeplanter-einsatz).
--
-- A series with "Nicht an Feiertagen" no longer drops the visit on a holiday:
-- it creates the visit and marks it with replan_reason = 'holiday' until the
-- office resolves it (keep, move or cancel). NULL means a binding plan, as
-- every existing row is. Published plans, the field app, hours, utilization,
-- forecast and billing leave out rows with a reason.
ALTER TABLE visits
    ADD COLUMN IF NOT EXISTS replan_reason TEXT
        CHECK (replan_reason IN ('holiday'));

-- Counts the unplanned visits of a week in the schedule.
CREATE INDEX IF NOT EXISTS visits_replan_idx ON visits (tenant_id, planned_start)
    WHERE replan_reason IS NOT NULL;
