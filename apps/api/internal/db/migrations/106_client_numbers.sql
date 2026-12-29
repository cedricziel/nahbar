-- Customer numbers (openspec change "kundennummer-und-pflegegrad"): one per
-- client, given on insert whoever creates the client, and never changed.
ALTER TABLE clients
    ADD COLUMN client_number TEXT NOT NULL DEFAULT '' CHECK (char_length(client_number) <= 30);

-- The prefix cannot end in a digit, so every number splits into prefix and
-- counter in one way only.
ALTER TABLE tenants
    ADD COLUMN client_number_prefix TEXT     NOT NULL DEFAULT ''
        CHECK (char_length(client_number_prefix) <= 10 AND client_number_prefix !~ '[0-9]$'),
    ADD COLUMN client_number_start  BIGINT   NOT NULL DEFAULT 10001 CHECK (client_number_start BETWEEN 1 AND 999999999),
    ADD COLUMN client_number_digits SMALLINT NOT NULL DEFAULT 5 CHECK (client_number_digits BETWEEN 1 AND 9);
GRANT UPDATE (client_number_prefix, client_number_start, client_number_digits) ON tenants TO matthias_app;

INSERT INTO history_exempt_tables (table_name, reason) VALUES
    ('client_number_series', 'counter behind the customer numbers')
ON CONFLICT (table_name) DO NOTHING;

-- The highest number ever given per prefix. It outlives a deleted client, so
-- that client's number is not given again.
CREATE TABLE client_number_series (
    tenant_id   UUID   NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    prefix      TEXT   NOT NULL,
    last_number BIGINT NOT NULL,
    PRIMARY KEY (tenant_id, prefix)
);
ALTER TABLE client_number_series ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_number_series FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON client_number_series
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);
GRANT SELECT, INSERT, UPDATE ON client_number_series TO matthias_app;

-- Existing clients get theirs in the order they were created. Nobody edited
-- them, so the numbers stay out of the change history.
ALTER TABLE clients DISABLE TRIGGER entity_change;
UPDATE clients c SET client_number = (10000 + n.position)::text
FROM (SELECT id, row_number() OVER (PARTITION BY tenant_id ORDER BY created_at, id) AS position
      FROM clients WHERE anonymized_at IS NULL) n
WHERE n.id = c.id;
ALTER TABLE clients ENABLE TRIGGER entity_change;
INSERT INTO client_number_series (tenant_id, prefix, last_number)
SELECT tenant_id, '', max(client_number::bigint) FROM clients WHERE client_number <> '' GROUP BY tenant_id;

CREATE UNIQUE INDEX clients_client_number_key ON clients (tenant_id, client_number) WHERE client_number <> '';

-- An imported client brings its number along and moves the counter past it; any
-- other gets the next one. The upsert locks the counter until the commit, so
-- two clients created at once get different numbers.
CREATE OR REPLACE FUNCTION number_client() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
DECLARE
    counter TEXT := substring(NEW.client_number FROM '[0-9]+$');
    fmt     RECORD;
    n       BIGINT;
BEGIN
    IF NEW.client_number <> '' THEN
        IF char_length(counter) <= 15 THEN
            INSERT INTO client_number_series AS s (tenant_id, prefix, last_number)
            VALUES (NEW.tenant_id, left(NEW.client_number, -char_length(counter)), counter::bigint)
            ON CONFLICT (tenant_id, prefix) DO UPDATE SET last_number = greatest(s.last_number, excluded.last_number);
        END IF;
        RETURN NEW;
    END IF;
    SELECT client_number_prefix AS prefix, client_number_start AS start, client_number_digits AS digits
    INTO fmt FROM tenants WHERE id = NEW.tenant_id;
    INSERT INTO client_number_series AS s (tenant_id, prefix, last_number)
    VALUES (NEW.tenant_id, fmt.prefix, fmt.start)
    ON CONFLICT (tenant_id, prefix) DO UPDATE SET last_number = greatest(s.last_number + 1, excluded.last_number)
    RETURNING last_number INTO n;
    NEW.client_number := fmt.prefix || lpad(n::text, greatest(fmt.digits, char_length(n::text)), '0');
    RETURN NEW;
END;
$$;
CREATE TRIGGER clients_number BEFORE INSERT ON clients
    FOR EACH ROW EXECUTE FUNCTION number_client();

-- Only the anonymisation may empty a number.
CREATE OR REPLACE FUNCTION keep_client_number() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    RAISE EXCEPTION 'a customer number cannot be changed' USING ERRCODE = 'check_violation';
END;
$$;
CREATE TRIGGER clients_keep_number BEFORE UPDATE OF client_number ON clients
    FOR EACH ROW WHEN (NEW.client_number <> '' AND NEW.client_number <> OLD.client_number)
    EXECUTE FUNCTION keep_client_number();
