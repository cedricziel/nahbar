-- Abweichende Vereinbarung je Kunde (openspec change "anfahrtspauschale-abweichend").
--
-- The office fixes an own amount per visit for a client and a flat add-on such
-- as the Anfahrtspauschale, valid from one day and optionally until another.
-- For visits inside that span the amount replaces the catalogue price of the
-- add-on; 0 means no fee. The periods of one client and one add-on never
-- overlap: the handler checks it under a lock on the client row, because
-- btree_gist is not installed.
--
-- The history tracks the table as the entity client_addon_price. The note is
-- free text; the anonymisation of the client empties it, the amount and the
-- period stay for the invoices.
CREATE TABLE client_addon_prices (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id       UUID        NOT NULL,
    service_type_id UUID        NOT NULL,
    amount_cents    INTEGER     NOT NULL CHECK (amount_cents >= 0),
    valid_from      DATE        NOT NULL,
    valid_to        DATE,
    note            TEXT        NOT NULL DEFAULT '',
    created_by      UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT client_addon_prices_period CHECK (valid_to IS NULL OR valid_to >= valid_from),
    CONSTRAINT client_addon_prices_client_fk FOREIGN KEY (tenant_id, client_id)
        REFERENCES clients (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT client_addon_prices_service_fk FOREIGN KEY (tenant_id, service_type_id)
        REFERENCES service_types (tenant_id, id) ON DELETE RESTRICT,
    CONSTRAINT client_addon_prices_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);
CREATE INDEX client_addon_prices_lookup_idx
    ON client_addon_prices (tenant_id, client_id, service_type_id, valid_from);

GRANT SELECT, INSERT, UPDATE, DELETE ON client_addon_prices TO matthias_app;

ALTER TABLE client_addon_prices ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_addon_prices FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON client_addon_prices;
CREATE POLICY tenant_isolation ON client_addon_prices
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('client_addon_prices', 'client_addon_price', '');

-- The amount the client agreed on for an add-on on a day, or NULL without an
-- agreement. The periods do not overlap, so at most one row matches.
CREATE OR REPLACE FUNCTION client_addon_price_at(p_client_id UUID, p_service_type_id UUID, p_day DATE) RETURNS INTEGER AS $$
    SELECT p.amount_cents FROM client_addon_prices p
    WHERE p.client_id = p_client_id AND p.service_type_id = p_service_type_id
      AND p.valid_from <= p_day AND (p.valid_to IS NULL OR p.valid_to >= p_day)
    ORDER BY p.valid_from DESC
    LIMIT 1
$$ LANGUAGE SQL STABLE;

-- assert_history_erasable refuses an entity it does not know, so it learns the
-- agreements. The function is extended in place instead of being redefined as
-- a whole, so the entities other migrations added to it stay.
DO $$
DECLARE
    def TEXT := pg_get_functiondef('assert_history_erasable(uuid, text, uuid[])'::regprocedure);
BEGIN
    IF position('client_addon_price' IN def) > 0 THEN
        RETURN;
    END IF;
    IF position('        ELSE true' IN def) = 0 THEN
        RAISE EXCEPTION 'migration 088 does not recognise assert_history_erasable';
    END IF;
    EXECUTE replace(def, '        ELSE true',
        E'        WHEN \'client_addon_price\' THEN EXISTS (SELECT 1 FROM client_addon_prices r WHERE r.tenant_id = p_tenant AND r.id = i.id\n'
        || E'                                               AND NOT person_erased(p_tenant, r.client_id, NULL))\n'
        || E'        ELSE true');
END
$$;
