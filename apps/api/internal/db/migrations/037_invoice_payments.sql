-- Payments and cuts (Kürzungen) booked against an issued invoice. The open
-- amount is the total less both; the invoice turns 'paid' when it reaches 0.
CREATE TABLE IF NOT EXISTS invoice_payments (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    invoice_id   UUID NOT NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('payment', 'cut')),
    paid_on      DATE NOT NULL,
    amount_cents INTEGER NOT NULL CHECK (amount_cents > 0),
    method       TEXT NOT NULL DEFAULT '' CHECK (method IN ('', 'ueberweisung', 'lastschrift', 'bar', 'sonstige')),
    reference    TEXT NOT NULL DEFAULT '' CHECK (char_length(reference) <= 200),
    reason       TEXT NOT NULL DEFAULT '' CHECK (char_length(reason) <= 500),
    created_by   UUID,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT invoice_payments_invoice_fk FOREIGN KEY (tenant_id, invoice_id)
        REFERENCES invoices (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT invoice_payments_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by),
    CONSTRAINT invoice_payments_cut_reason CHECK (kind <> 'cut' OR reason <> '')
);

CREATE INDEX IF NOT EXISTS invoice_payments_invoice_idx ON invoice_payments (tenant_id, invoice_id);

GRANT SELECT, INSERT, DELETE ON invoice_payments TO matthias_app;

ALTER TABLE invoice_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE invoice_payments FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON invoice_payments;
CREATE POLICY tenant_isolation ON invoice_payments
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('invoice_payments', 'invoice_payment');

-- Invoices marked paid before payments existed were paid in full.
INSERT INTO invoice_payments (tenant_id, invoice_id, kind, paid_on, amount_cents, method, reference)
SELECT i.tenant_id, i.id, 'payment', COALESCE(i.paid_at, i.issued_at, i.created_at)::date, i.total_cents, 'sonstige', 'Übernahme'
FROM invoices i
WHERE i.status = 'paid' AND i.total_cents > 0
  AND NOT EXISTS (SELECT 1 FROM invoice_payments p WHERE p.invoice_id = i.id);
