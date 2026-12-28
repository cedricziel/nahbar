-- Abtretungstext aus den Stammdaten (openspec changes
-- "abtretung-bei-unterschrift" and "budgetkaskade"). clients and care_proofs
-- stay tracked by track_entity.

-- Which budgets the client uses, next to relief_in_use. Verhinderungspflege
-- counts as used where the office preselected it or visits were planned as such.
ALTER TABLE clients
    ADD COLUMN verhinderung_in_use BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN umwandlung_in_use   BOOLEAN NOT NULL DEFAULT false;

-- The assignment lines of a proof, fixed with the month's signature or its
-- release. NULL while the proof follows the declarations.
ALTER TABLE care_proofs ADD COLUMN assignment_lines TEXT[];

-- The conversion is not a change anybody made, so it stays out of the history.
ALTER TABLE clients DISABLE TRIGGER entity_change;
UPDATE clients c SET verhinderung_in_use = true
WHERE c.assignment_default_verhinderung
   OR EXISTS (SELECT 1 FROM visits v JOIN service_types s ON s.id = v.service_type_id
              WHERE v.tenant_id = c.tenant_id AND v.client_id = c.id AND s.category = 'verhinderungspflege');
ALTER TABLE clients ENABLE TRIGGER entity_change;

-- Signed and released proofs keep the line they printed so far.
ALTER TABLE care_proofs DISABLE TRIGGER entity_change;
UPDATE care_proofs SET assignment_lines =
    CASE WHEN assignment_entlastung OR assignment_verhinderung
         THEN ARRAY['Abtretung: ' || concat_ws(', ',
                  CASE WHEN assignment_entlastung THEN 'Entlastungsbetrag (§ 45b SGB XI)' END,
                  CASE WHEN assignment_verhinderung THEN 'Verhinderungspflege (§ 39 SGB XI)' END)]
         ELSE '{}' END
WHERE signed_at IS NOT NULL OR locked_at IS NOT NULL;
ALTER TABLE care_proofs ENABLE TRIGGER entity_change;
