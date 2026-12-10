-- Besonderheiten am Einsatz (openspec change einsatz-besonderheit): who wrote
-- the Besonderheit of the carer (notes) and the one of the office (team_hint),
-- and when. Rows from before carry the text without author and time.
ALTER TABLE visits
    ADD COLUMN IF NOT EXISTS notes_by      UUID,
    ADD COLUMN IF NOT EXISTS notes_at      TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS team_hint_by  UUID,
    ADD COLUMN IF NOT EXISTS team_hint_at  TIMESTAMPTZ;

ALTER TABLE visits
    ADD CONSTRAINT visits_notes_by_fkey FOREIGN KEY (tenant_id, notes_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (notes_by),
    ADD CONSTRAINT visits_team_hint_by_fkey FOREIGN KEY (tenant_id, team_hint_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (team_hint_by);
