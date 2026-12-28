-- Billing records are kept eight years (§ 147 Abs. 3 AO, § 257 Abs. 4 HGB and
-- § 14b UStG since 2025), by default and at the least.
--
-- Only tenants created from now on get the shorter default. Every existing
-- tenant has its period stored, and nobody can tell a chosen ten from the old
-- default, so no existing record is deleted earlier than before.
ALTER TABLE tenants
    ALTER COLUMN billing_record_retention_years SET DEFAULT 8,
    DROP CONSTRAINT IF EXISTS tenants_billing_record_retention_years_check,
    ADD CONSTRAINT tenants_billing_record_retention_years_check
        CHECK (billing_record_retention_years BETWEEN 8 AND 30);
