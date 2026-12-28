-- Care reform PNOG from 2027-01-01 (openspec change budget-2027): the
-- Entlastungsbetrag is granted per calendar quarter and Verhinderungspflege
-- has a yearly cap per Pflegegrad. Promulgation was still open on 2026-12-22.

-- NULL is an amount for every Pflegegrad.
ALTER TABLE budget_rate_defaults
    ADD COLUMN care_level SMALLINT CHECK (care_level BETWEEN 1 AND 5),
    DROP CONSTRAINT budget_rate_defaults_pkey,
    ADD CONSTRAINT budget_rate_defaults_key UNIQUE NULLS NOT DISTINCT (kind, valid_from, care_level);

INSERT INTO budget_rate_defaults (kind, valid_from, care_level, amount_cents, source) VALUES
    ('verhinderung', '2027-01-01', 2, 110000, 'PNOG, Verhinderungspflege Pflegegrad 2, 1.100 EUR je Kalenderjahr'),
    ('verhinderung', '2027-01-01', 3, 165000, 'PNOG, Verhinderungspflege Pflegegrad 3, 1.650 EUR je Kalenderjahr'),
    ('verhinderung', '2027-01-01', 4, 237500, 'PNOG, Verhinderungspflege Pflegegrad 4, 2.375 EUR je Kalenderjahr'),
    ('verhinderung', '2027-01-01', 5, 300000, 'PNOG, Verhinderungspflege Pflegegrad 5, 3.000 EUR je Kalenderjahr');

-- How the Entlastungsbetrag accrues, for whole calendar years. The amounts in
-- budget_rate_defaults, budget_rates and clients stay monthly; a quarter is
-- three of them, so amounts a tenant or client set keep applying.
CREATE TABLE budget_accrual_defaults (
    valid_from DATE PRIMARY KEY CHECK (extract(month FROM valid_from) = 1 AND extract(day FROM valid_from) = 1),
    period     TEXT NOT NULL CHECK (period IN ('month', 'quarter')),
    source     TEXT NOT NULL
);

INSERT INTO budget_accrual_defaults (valid_from, period, source) VALUES
    ('2017-01-01', 'month',   '§ 45b Abs. 1 SGB XI, Übertrag bis 30.06. des Folgejahres'),
    ('2027-01-01', 'quarter', '§ 45b SGB XI in der Fassung des PNOG, 393 EUR je Kalendervierteljahr ohne Übertrag');

GRANT SELECT ON budget_accrual_defaults TO matthias_app;
