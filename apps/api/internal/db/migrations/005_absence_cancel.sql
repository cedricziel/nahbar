-- Absences can be cancelled (Storno) or withdrawn; cancelled rows keep their
-- history but no longer count towards the vacation balance or overlap checks.
ALTER TABLE absences DROP CONSTRAINT IF EXISTS absences_status_check;
ALTER TABLE absences ADD CONSTRAINT absences_status_check
    CHECK (status IN ('requested','approved','rejected','cancelled'));
ALTER TABLE absences ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMPTZ;
