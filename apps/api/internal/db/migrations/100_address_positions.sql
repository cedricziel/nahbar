-- Position of an address and how it came about (openspec change
-- "adresskoordinaten"). geo_status is 'found' or 'manual' for a known position;
-- every other status goes with 0,0, which no reader takes for a position.
ALTER TABLE clients   ADD COLUMN geo_status TEXT NOT NULL DEFAULT 'open'
    CHECK (geo_status IN ('open', 'found', 'manual', 'not_found', 'ambiguous', 'outside'));
ALTER TABLE employees ADD COLUMN geo_status TEXT NOT NULL DEFAULT 'open'
    CHECK (geo_status IN ('open', 'found', 'manual', 'not_found', 'ambiguous', 'outside'));
ALTER TABLE tenants   ADD COLUMN geo_status TEXT NOT NULL DEFAULT 'open'
    CHECK (geo_status IN ('open', 'found', 'manual', 'not_found', 'ambiguous', 'outside'));

-- The status says as little to the change log and to webhooks as the
-- coordinates do. track_tenant_tables() rebuilds the triggers with it.
INSERT INTO history_excluded_columns (table_name, attnum)
SELECT attrelid::regclass::text, attnum FROM pg_attribute
WHERE attrelid IN ('clients'::regclass, 'employees'::regclass, 'tenants'::regclass) AND attname = 'geo_status'
ON CONFLICT DO NOTHING;
SELECT track_tenant_tables();
SELECT track_entity('tenants', 'tenant', 'geo_status,office_lat,office_lng');

-- The old defaults put everyone without coordinates into the centre of
-- Düsseldorf. They stood for a missing position and become one. Trips stay as
-- they are.
ALTER TABLE clients   ALTER COLUMN lat SET DEFAULT 0,        ALTER COLUMN lng SET DEFAULT 0;
ALTER TABLE employees ALTER COLUMN home_lat SET DEFAULT 0,   ALTER COLUMN home_lng SET DEFAULT 0;
ALTER TABLE tenants   ALTER COLUMN office_lat SET DEFAULT 0, ALTER COLUMN office_lng SET DEFAULT 0;
UPDATE tenants   SET office_lat = 0, office_lng = 0 WHERE office_lat = 51.2277 AND office_lng = 6.7735;
UPDATE employees SET home_lat = 0, home_lng = 0
    WHERE anonymized_at IS NOT NULL OR (home_lat = 51.2277 AND home_lng = 6.7735);
UPDATE clients   SET lat = 0, lng = 0
    WHERE anonymized_at IS NOT NULL OR (lat = 51.2277 AND lng = 6.7735);

-- Any other coordinates were sent on purpose.
UPDATE tenants   SET geo_status = 'manual' WHERE (office_lat, office_lng) <> (0, 0);
UPDATE employees SET geo_status = 'manual' WHERE (home_lat, home_lng) <> (0, 0);
UPDATE clients   SET geo_status = 'manual' WHERE (lat, lng) <> (0, 0);

GRANT UPDATE (office_lat, office_lng, geo_status) ON tenants TO matthias_app;
