ALTER TABLE clients
    ADD COLUMN care_hints TEXT NOT NULL DEFAULT '' CHECK (char_length(care_hints) <= 500);

ALTER TABLE visits
    ADD COLUMN team_hint TEXT NOT NULL DEFAULT '' CHECK (char_length(team_hint) <= 500);
