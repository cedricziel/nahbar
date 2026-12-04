-- A credit note points at the invoice it cancels, so exports can reference the
-- original number without parsing the note. Existing credit notes are linked
-- through the "Storno zu <number>: ..." note that cancelInvoice wrote.
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS cancels_invoice_id UUID;
ALTER TABLE invoices ADD CONSTRAINT invoices_cancels_invoice_fk
    FOREIGN KEY (tenant_id, cancels_invoice_id) REFERENCES invoices(tenant_id, id);

UPDATE invoices cn SET cancels_invoice_id = o.id
FROM invoices o
WHERE cn.cancels_invoice_id IS NULL AND o.tenant_id = cn.tenant_id
  AND o.number = substring(cn.notes from '^Storno zu (\S+):');
