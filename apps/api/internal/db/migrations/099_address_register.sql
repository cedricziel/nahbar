-- Register of the house addresses in North Rhine-Westphalia (openspec change
-- "adresskoordinaten"), loaded by cmd/addresses from open data. It holds no
-- personal data and no tenant; the application role may only read it.
--
-- One row per municipality and street. houses lists "<number><suffix>:<lat>,<lng>"
-- separated by ";" and repeats a number that exists at several places.
CREATE TABLE address_register_streets (
    place_key  TEXT NOT NULL,
    street_key TEXT NOT NULL,
    houses     TEXT NOT NULL,
    PRIMARY KEY (place_key, street_key)
);

CREATE TABLE address_register_state (
    singleton BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
    loaded_at TIMESTAMPTZ NOT NULL,
    data_date TEXT NOT NULL,
    addresses INTEGER NOT NULL
);

REVOKE ALL ON address_register_streets, address_register_state FROM matthias_app;
GRANT SELECT ON address_register_streets, address_register_state TO matthias_app;
