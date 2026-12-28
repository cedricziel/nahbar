-- Einkaufsfahrten (openspec change "einkaufsfahrten"): kilometres the carer
-- drives with the client during a visit. They stand beside the trips derived
-- from check-in and check-out and never carry a leg, so the chain rebuild does
-- not touch them. A trip in a company car is documented with a rate of 0.
ALTER TABLE trips
    ADD COLUMN kind        TEXT    NOT NULL DEFAULT 'travel' CHECK (kind IN ('travel','shopping')),
    ADD COLUMN company_car BOOLEAN NOT NULL DEFAULT false,
    ADD CONSTRAINT trips_shopping_check CHECK (
        kind = 'travel' OR (leg IS NULL AND distance_km > 0 AND distance_km <= 300)),
    ADD CONSTRAINT trips_company_car_check CHECK (
        NOT company_car OR (kind = 'shopping' AND rate_cents = 0 AND amount_cents = 0));
