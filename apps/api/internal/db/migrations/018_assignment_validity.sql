-- The period the client's Abtretungserklärung covers. Invoices to the payer
-- outside it need an explicit confirmation. NULL means no limit on that side.
ALTER TABLE clients ADD COLUMN IF NOT EXISTS assignment_valid_from DATE;
ALTER TABLE clients ADD COLUMN IF NOT EXISTS assignment_valid_until DATE;
ALTER TABLE clients DROP CONSTRAINT IF EXISTS clients_assignment_validity;
ALTER TABLE clients ADD CONSTRAINT clients_assignment_validity
    CHECK (assignment_valid_until IS NULL OR assignment_valid_from IS NULL OR assignment_valid_until >= assignment_valid_from);
