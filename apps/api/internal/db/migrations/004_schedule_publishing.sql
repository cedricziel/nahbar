-- Publishing state lives on the visit: a visit is a draft until a planner
-- publishes its week. `changed` flags published visits edited afterwards
-- (move, substitution) until the next publish. `original_employee_id` keeps
-- the replaced employee when a substitute takes over.
ALTER TABLE visits ADD COLUMN IF NOT EXISTS published_at TIMESTAMPTZ;
ALTER TABLE visits ADD COLUMN IF NOT EXISTS changed BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE visits ADD COLUMN IF NOT EXISTS original_employee_id UUID REFERENCES employees(id) ON DELETE SET NULL;

-- Visits that exist before this migration were already visible to field staff.
UPDATE visits SET published_at = created_at WHERE published_at IS NULL;
