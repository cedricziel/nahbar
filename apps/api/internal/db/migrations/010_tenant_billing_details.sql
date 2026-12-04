-- Billing details printed on invoices and dunning letters. An invoice cannot be
-- issued until holder and IBAN are set; drafts stay possible without them.
ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS account_holder TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS iban           TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS bic            TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS bank_name      TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS invoice_footer TEXT NOT NULL DEFAULT '' CHECK (char_length(invoice_footer) <= 500);

-- The settings screen edits only these columns plus the tax number and IK number
-- printed next to them; name, address and slug stay read-only for the app role.
GRANT UPDATE (tax_id, ik_number, account_holder, iban, bic, bank_name, invoice_footer) ON tenants TO matthias_app;
