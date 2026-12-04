-- A trip derived from check-in/check-out is identified by the visit it belongs
-- to and its role in the day chain: 'to' arrives at the visit, 'return' leaves
-- the visit for home or office. This lets the chain be rebuilt idempotently.
ALTER TABLE trips ADD COLUMN IF NOT EXISTS leg TEXT CHECK (leg IN ('to','return'));
CREATE UNIQUE INDEX IF NOT EXISTS trips_visit_leg_idx ON trips (visit_id, leg) WHERE leg IS NOT NULL;
