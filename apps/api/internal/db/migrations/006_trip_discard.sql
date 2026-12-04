-- Incomplete trips that nobody can complete are discarded, not deleted, so the
-- chain rebuild does not derive them again and the decision stays auditable.
ALTER TABLE trips DROP CONSTRAINT IF EXISTS trips_status_check;
ALTER TABLE trips ADD CONSTRAINT trips_status_check CHECK (status IN ('planned','complete','incomplete','discarded'));
