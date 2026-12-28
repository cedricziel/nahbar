-- Abtretung bei der Monatsunterschrift (openspec change
-- "abtretung-bei-unterschrift"). care_proofs and clients stay tracked by
-- track_entity, so the new columns enter the change history on their own.

-- What the client chose with the signature under the month. Both are NULL when
-- she was not asked: proofs signed before this migration and signatures from
-- app versions that do not send a choice.
ALTER TABLE care_proofs
    ADD COLUMN IF NOT EXISTS assignment_entlastung   BOOLEAN,
    ADD COLUMN IF NOT EXISTS assignment_verhinderung BOOLEAN;
ALTER TABLE care_proofs DROP CONSTRAINT IF EXISTS care_proofs_assignment_choice;
ALTER TABLE care_proofs ADD CONSTRAINT care_proofs_assignment_choice
    CHECK (num_nonnulls(assignment_entlastung, assignment_verhinderung) IN (0, 2)
           AND (assignment_entlastung IS NULL OR signed_at IS NOT NULL));

-- The preselection the office sets. NULL for § 45b means the office has not set
-- one: it then follows assignment_signed and its validity in the signed month.
ALTER TABLE clients
    ADD COLUMN IF NOT EXISTS assignment_default_entlastung   BOOLEAN,
    ADD COLUMN IF NOT EXISTS assignment_default_verhinderung BOOLEAN NOT NULL DEFAULT false;
