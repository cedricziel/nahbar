-- "Kennung": free text by which the office identifies a client. clients stays
-- tracked by track_entity, so the column enters the change history on its own.
ALTER TABLE clients
    ADD COLUMN IF NOT EXISTS identifier TEXT NOT NULL DEFAULT '' CHECK (char_length(identifier) <= 100);
