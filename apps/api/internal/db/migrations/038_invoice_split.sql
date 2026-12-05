-- A private invoice for the part of a payer invoice the budget does not cover
-- points to that payer invoice.
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS split_from_invoice_id UUID;
ALTER TABLE invoices ADD CONSTRAINT invoices_split_from_fk
    FOREIGN KEY (tenant_id, split_from_invoice_id) REFERENCES invoices (tenant_id, id);
CREATE INDEX IF NOT EXISTS invoices_split_from_idx ON invoices (tenant_id, split_from_invoice_id)
    WHERE split_from_invoice_id IS NOT NULL;
