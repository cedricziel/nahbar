-- The day by which vacation carried over from the previous year must be taken;
-- what is left lapses after it. Each tenant sets its own, 31 March by default.
ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS vacation_carryover_cutoff_month SMALLINT NOT NULL DEFAULT 3
        CHECK (vacation_carryover_cutoff_month BETWEEN 1 AND 12),
    ADD COLUMN IF NOT EXISTS vacation_carryover_cutoff_day SMALLINT NOT NULL DEFAULT 31
        CHECK (vacation_carryover_cutoff_day BETWEEN 1 AND 31);

GRANT UPDATE (vacation_carryover_cutoff_month, vacation_carryover_cutoff_day) ON tenants TO matthias_app;
