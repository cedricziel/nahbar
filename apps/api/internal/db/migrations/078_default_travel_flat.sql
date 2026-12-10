-- Every tenant gets the catalogue entry "Anfahrtspauschale" (AF, a flat 5,00 €
-- per visit, category Entlastung). It hangs on no service: the office assigns
-- it, so no running billing changes unasked. A tenant that already has a
-- service with the code AF or a flat service called Anfahrtspauschale keeps its
-- own and gets no second one. The values mirror DefaultTravelFlat in
-- default_travel_flat.go; a test keeps them equal.
WITH missing AS (
    SELECT t.id FROM tenants t
    WHERE NOT EXISTS (
        SELECT 1 FROM service_types s
        WHERE s.tenant_id = t.id
          AND (s.code = 'AF' OR (lower(s.name) = 'anfahrtspauschale' AND s.billing_unit = 'per_visit')))
), added AS (
    INSERT INTO service_types (tenant_id, code, name, category, price_cents, unit, active, billing_unit)
    SELECT id, 'AF', 'Anfahrtspauschale', 'entlastung', 500, 'Einsatz', true, 'per_visit' FROM missing
    ON CONFLICT (tenant_id, code) DO NOTHING
    RETURNING tenant_id, id
)
INSERT INTO service_price_versions (tenant_id, service_type_id, price_cents, valid_from)
SELECT tenant_id, id, 500, current_date FROM added
ON CONFLICT DO NOTHING;
