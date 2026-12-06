-- The minutes an invoice bills for a visit, rounded up to started quarter
-- hours (openspec change "abrechnungstakt"), frozen when the invoice is
-- generated. NULL for visits of invoices generated before the quarter-hour
-- clock: the budget account keeps their exact minutes, so it still matches
-- those invoices. visits stays tracked by track_entity, so the column enters
-- the change history on its own.
ALTER TABLE visits ADD COLUMN IF NOT EXISTS billed_minutes INTEGER CHECK (billed_minutes > 0);
