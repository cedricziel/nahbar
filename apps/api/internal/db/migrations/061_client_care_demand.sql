-- Care demand of a client: how often (visits per interval) and how long
-- (minutes per visit) the client is cared for. NULL means not recorded; a
-- duration without a rhythm is allowed. The change history picks the columns
-- up through the existing track_entity('clients', ...) trigger.
ALTER TABLE clients
    ADD COLUMN care_visits         SMALLINT CHECK (care_visits BETWEEN 1 AND 7),
    ADD COLUMN care_interval_weeks SMALLINT CHECK (care_interval_weeks IN (1, 2)),
    ADD COLUMN care_minutes        SMALLINT CHECK (care_minutes BETWEEN 15 AND 600),
    ADD CONSTRAINT clients_care_rhythm_check CHECK (
        (care_visits IS NULL) = (care_interval_weeks IS NULL)
        AND (care_interval_weeks IS DISTINCT FROM 2 OR care_visits = 1));
