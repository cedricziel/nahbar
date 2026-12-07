-- Wishes a client has about a substitute (openspec change
-- "vertretungsvorschlag"): whether they want one at all, whom they prefer and
-- whom they do not want. The clients table is tracked by record_entity_change,
-- so the three columns enter the change history on their own.

ALTER TABLE clients
    ADD COLUMN IF NOT EXISTS substitute_wanted BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS preferred_employee_ids UUID[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS excluded_employee_ids UUID[] NOT NULL DEFAULT '{}';

-- Clients that name the same carer as preferred and excluded are refused by the
-- API with 422; the constraint below keeps the stored rows consistent as well.
ALTER TABLE clients DROP CONSTRAINT IF EXISTS clients_substitute_wishes_disjoint;
ALTER TABLE clients ADD CONSTRAINT clients_substitute_wishes_disjoint
    CHECK (preferred_employee_ids && excluded_employee_ids = false);

-- When the office telephoned a client without app access about a substitute.
ALTER TABLE visits ADD COLUMN IF NOT EXISTS client_informed_at TIMESTAMPTZ;
