-- Payment term per kind of recipient (openspec change
-- "zahlungsziel-privat-und-kasse"): payment_term_days now counts for private
-- invoices, payment_term_payer_days for those to a payer, and a payer may have
-- its own. A tenant that never changed the 14 days gets the new presets, any
-- other keeps its value for both.
ALTER TABLE tenants ADD COLUMN payment_term_payer_days SMALLINT NOT NULL DEFAULT 28
    CHECK (payment_term_payer_days BETWEEN 0 AND 90);
UPDATE tenants SET payment_term_payer_days = payment_term_days WHERE payment_term_days <> 14;
UPDATE tenants SET payment_term_days = 10 WHERE payment_term_days = 14;
ALTER TABLE tenants ALTER COLUMN payment_term_days SET DEFAULT 10;
GRANT UPDATE (payment_term_payer_days) ON tenants TO matthias_app;

ALTER TABLE payers ADD COLUMN payment_term_days SMALLINT CHECK (payment_term_days BETWEEN 0 AND 90);
