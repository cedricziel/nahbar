-- Double staffing: a client may need two carers at once. A double-staffed
-- series is two series sharing staffing_pair_id, and each visit date of the
-- pair is two visits sharing staffing_pair_key; every row keeps exactly one
-- carer. care_staff is part of the care demand; the change history picks it up
-- through the existing track_entity('clients', ...) trigger.
ALTER TABLE clients
    ADD COLUMN care_staff SMALLINT NOT NULL DEFAULT 1 CHECK (care_staff IN (1, 2));

ALTER TABLE assignments ADD COLUMN staffing_pair_id UUID;
CREATE INDEX assignments_staffing_pair_idx ON assignments (tenant_id, staffing_pair_id)
    WHERE staffing_pair_id IS NOT NULL;

ALTER TABLE visits ADD COLUMN staffing_pair_key UUID;
CREATE INDEX visits_staffing_pair_idx ON visits (tenant_id, staffing_pair_key)
    WHERE staffing_pair_key IS NOT NULL;
