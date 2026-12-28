-- Payers are the fourth import kind with saved column mappings.
ALTER TABLE import_presets DROP CONSTRAINT IF EXISTS import_presets_kind_check;
ALTER TABLE import_presets ADD CONSTRAINT import_presets_kind_check
    CHECK (kind IN ('clients', 'employees', 'assignments', 'payers'));
