-- A service is billed by time (as before) or as a flat amount per visit. A
-- service by time may name one flat service as its add-on, which every billed
-- visit of the main service triggers once, such as the "Anfahrtspauschale".
ALTER TABLE service_types
    ADD COLUMN billing_unit TEXT NOT NULL DEFAULT 'minutes' CHECK (billing_unit IN ('minutes', 'per_visit')),
    ADD COLUMN addon_service_type_id UUID,
    ADD CONSTRAINT service_types_addon_fk
        FOREIGN KEY (tenant_id, addon_service_type_id)
        REFERENCES service_types (tenant_id, id) ON DELETE SET NULL (addon_service_type_id),
    ADD CONSTRAINT service_types_addon_not_self CHECK (addon_service_type_id IS NULL OR addon_service_type_id <> id),
    ADD CONSTRAINT service_types_addon_only_timed CHECK (addon_service_type_id IS NULL OR billing_unit = 'minutes');

-- The count of a flat line; NULL on lines by time.
ALTER TABLE invoice_lines ADD COLUMN quantity INTEGER;

-- The add-on amount a visit was billed with, frozen at invoicing like
-- billed_minutes; NULL until then and on visits of a service without add-on.
ALTER TABLE visits ADD COLUMN addon_cents INTEGER CHECK (addon_cents >= 0);
