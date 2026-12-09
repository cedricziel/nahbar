-- Service type of the care demand of a client: what kind of care the visits
-- are (companionship, housekeeping, ...). NULL means not recorded. The
-- composite key keeps the service type inside the tenant; a deleted service
-- type clears only this column. The change history picks the column up
-- through the existing track_entity('clients', ...) trigger.
ALTER TABLE clients
    ADD COLUMN care_service_type_id UUID,
    ADD CONSTRAINT clients_care_service_type_fk
        FOREIGN KEY (tenant_id, care_service_type_id)
        REFERENCES service_types (tenant_id, id) ON DELETE SET NULL (care_service_type_id);
