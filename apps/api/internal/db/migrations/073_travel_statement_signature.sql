-- The employee confirms an approved travel statement with a signature
-- (openspec change "fahrtkostenabrechnung-unterschrift"). The status stays
-- "approved"; signed_at tells the statement is signed and from then on cannot
-- be signed again.

ALTER TABLE travel_statements
    ADD COLUMN signed_at      TIMESTAMPTZ,
    ADD COLUMN signed_by      UUID,
    ADD COLUMN signature_data TEXT NOT NULL DEFAULT '',
    ADD CONSTRAINT travel_statements_signed_by_tenant_fkey
        FOREIGN KEY (tenant_id, signed_by) REFERENCES users (tenant_id, id) ON DELETE SET NULL (signed_by),
    ADD CONSTRAINT travel_statements_signature_check
        CHECK ((signed_at IS NULL) = (signature_data = ''));

-- The history records that the statement was signed, never the image.
SELECT track_entity('travel_statements', 'travel_statement', 'signature_data');
