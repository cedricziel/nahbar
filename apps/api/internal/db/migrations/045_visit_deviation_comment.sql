-- Why a visit ran more than 30 minutes over or under its plan, written by the
-- field worker at check-out (openspec change "abrechnungstakt"). It is kept
-- apart from the optional report in notes. visits stays tracked by
-- track_entity, so the column enters the change history on its own.
ALTER TABLE visits ADD COLUMN IF NOT EXISTS deviation_comment TEXT NOT NULL DEFAULT '';
