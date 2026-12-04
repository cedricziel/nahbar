-- Krankenversichertennummer (KVNR) of the insured person; invoices to a payer must name it.
ALTER TABLE clients ADD COLUMN IF NOT EXISTS insurance_number TEXT NOT NULL DEFAULT ''
    CHECK (insurance_number = '' OR insurance_number ~ '^[A-Z][0-9]{9}$');
