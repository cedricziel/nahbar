-- The § 45b allowance next to the base wage, and the scope of "Löhne ansehen"
-- (openspec change "lohn-zulage-und-einsicht").

-- hourly_cents now means the base wage per hour; it keeps its name so the change
-- history and the data access export of earlier states stay readable. Existing
-- rows keep their value without an allowance, so no total hourly wage changes.
-- The total is hourly_cents + coalesce(allowance_45b_cents, 0) and is not stored.
ALTER TABLE employee_wages
    ADD COLUMN allowance_45b_cents INTEGER CHECK (allowance_45b_cents > 0),
    ADD CONSTRAINT employee_wages_allowance_needs_hourly CHECK (allowance_45b_cents IS NULL OR hourly_cents IS NOT NULL);

-- verguetung.lesen gains the scopes "alle" and "team". A custom role that held it
-- without a scope reached every wage and keeps doing so.
UPDATE roles SET permissions = array_replace(permissions, 'verguetung.lesen', 'verguetung.lesen:alle')
WHERE 'verguetung.lesen' = ANY (permissions);
