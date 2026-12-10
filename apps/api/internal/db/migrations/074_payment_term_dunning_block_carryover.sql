-- Payment term, dunning block and carry-over of the open rest to the next
-- invoice (openspec change rechnung-mahnsperre-uebertrag).

-- Days between issuing and due date; applies to invoices issued afterwards.
ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS payment_term_days SMALLINT NOT NULL DEFAULT 14
        CHECK (payment_term_days BETWEEN 0 AND 90);
GRANT UPDATE (payment_term_days) ON tenants TO matthias_app;

-- The due date the invoice was issued with, kept when the office agrees a later
-- payment date. NULL while the due date is the original one.
ALTER TABLE invoices ADD COLUMN IF NOT EXISTS original_due_date DATE;

-- Dunning block: set when a reason is given and not past dunning_block_until.
ALTER TABLE invoices
    ADD COLUMN IF NOT EXISTS dunning_block_reason TEXT NOT NULL DEFAULT ''
        CHECK (char_length(dunning_block_reason) <= 500),
    ADD COLUMN IF NOT EXISTS dunning_block_until DATE,
    ADD COLUMN IF NOT EXISTS dunning_blocked_by UUID,
    ADD COLUMN IF NOT EXISTS dunning_blocked_at TIMESTAMPTZ;

-- Carry-over: a booking that closes the open rest, carried by a line of the
-- next invoice to the same recipient.
ALTER TABLE invoice_payments DROP CONSTRAINT IF EXISTS invoice_payments_kind_check;
ALTER TABLE invoice_payments
    ADD CONSTRAINT invoice_payments_kind_check CHECK (kind IN ('payment', 'cut', 'carryover'));

ALTER TABLE invoice_payments
    ADD CONSTRAINT invoice_payments_tenant_id_key UNIQUE (tenant_id, id);
ALTER TABLE invoice_lines
    ADD COLUMN IF NOT EXISTS carryover BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS carryover_payment_id UUID,
    ADD CONSTRAINT invoice_lines_carryover_fk FOREIGN KEY (tenant_id, carryover_payment_id)
        REFERENCES invoice_payments (tenant_id, id);
CREATE INDEX IF NOT EXISTS invoice_lines_carryover_idx ON invoice_lines (carryover_payment_id)
    WHERE carryover_payment_id IS NOT NULL;
