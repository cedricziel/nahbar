-- Visits the office cancelled, marked as missed, corrected or entered after
-- the fact (openspec change "einsatzkorrekturen"). visits stays tracked by
-- track_entity, so the new columns enter the change history on their own.
ALTER TABLE visits
    ADD COLUMN IF NOT EXISTS status_reason     TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS short_notice      BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS correction_reason TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS manual_entry      BOOLEAN NOT NULL DEFAULT false;
