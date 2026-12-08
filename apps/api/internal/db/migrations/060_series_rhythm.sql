-- A series runs every week or every second week. The start week of a 14-day
-- series is the Monday it begins counting from; existing series stay weekly.
ALTER TABLE assignments
    ADD COLUMN interval_weeks SMALLINT NOT NULL DEFAULT 1 CHECK (interval_weeks IN (1, 2)),
    ADD COLUMN anchor_week DATE,
    ADD CONSTRAINT assignments_anchor_check CHECK (
        (interval_weeks = 1 AND anchor_week IS NULL)
        OR (interval_weeks = 2 AND anchor_week IS NOT NULL AND EXTRACT(ISODOW FROM anchor_week) = 1));
