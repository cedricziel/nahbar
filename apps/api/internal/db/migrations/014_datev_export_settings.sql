-- Accounts and numbers for the DATEV posting batch export. Defaults: SKR 03
-- account 8100 (tax-free revenue, § 4 Nr. 8 ff. UStG; SKR 04: 4100) and the
-- first debtor account 10000 as a collective debtor.
ALTER TABLE tenants
    ADD COLUMN IF NOT EXISTS datev_consultant_number INTEGER NOT NULL DEFAULT 1001
        CHECK (datev_consultant_number BETWEEN 1001 AND 9999999),
    ADD COLUMN IF NOT EXISTS datev_client_number INTEGER NOT NULL DEFAULT 1
        CHECK (datev_client_number BETWEEN 1 AND 99999),
    ADD COLUMN IF NOT EXISTS datev_revenue_account INTEGER NOT NULL DEFAULT 8100
        CHECK (datev_revenue_account BETWEEN 1000 AND 9999),
    ADD COLUMN IF NOT EXISTS datev_debtor_account INTEGER NOT NULL DEFAULT 10000
        CHECK (datev_debtor_account BETWEEN 10000 AND 99999);

GRANT UPDATE (datev_consultant_number, datev_client_number, datev_revenue_account, datev_debtor_account)
    ON tenants TO matthias_app;
