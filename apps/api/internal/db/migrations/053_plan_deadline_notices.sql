-- The reminder that a week's plan still holds drafts (openspec change
-- "planveroeffentlichung") is a notice about a week, not a visit. week_start
-- names that week, and the index lets each login get at most one reminder of
-- a kind per week, also when two requests create it at the same time.
ALTER TABLE notices ADD COLUMN IF NOT EXISTS week_start DATE;

CREATE UNIQUE INDEX IF NOT EXISTS notices_week_idx
    ON notices (tenant_id, user_id, kind, week_start) WHERE week_start IS NOT NULL;
