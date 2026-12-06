-- Who released a visit in the day review (openspec change "leistungsfreigabe").
-- reviewed_at came with 046; visits stays tracked by track_entity, so the
-- release also enters the change history on its own.
ALTER TABLE visits
    ADD COLUMN IF NOT EXISTS reviewed_by UUID;

ALTER TABLE visits
    DROP CONSTRAINT IF EXISTS visits_reviewed_by_fk,
    ADD CONSTRAINT visits_reviewed_by_fk FOREIGN KEY (tenant_id, reviewed_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (reviewed_by);
