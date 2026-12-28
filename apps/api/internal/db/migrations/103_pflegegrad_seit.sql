-- Pflegegrad 1 and the Entlastungsbetrag from 2027 (openspec change budget-2027).

-- First day of the current Pflegegrad; NULL while not recorded.
ALTER TABLE clients ADD COLUMN care_level_since DATE;

-- From valid_from on, Pflegegrad 1 gets the Entlastungsbetrag only when it was
-- held before valid_from, and only until this day. NULL sets no limit.
ALTER TABLE budget_accrual_defaults ADD COLUMN care_level_1_until DATE;
UPDATE budget_accrual_defaults SET care_level_1_until = '2028-06-30' WHERE valid_from = '2027-01-01';
