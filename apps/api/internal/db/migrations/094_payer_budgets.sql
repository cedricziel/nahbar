-- Kassen & Kostenträger (openspec change "kassenstammdaten"): who pays each
-- budget, where its invoice goes, and whom to call. payers stays tracked by
-- track_entity, so the new columns enter the change history on their own.
--
-- <budget>_payment: 'self' the payer pays, 'other' another payer record does,
-- 'none' nobody does, '' the office has not decided yet. Only a Pflegekasse has
-- a preset; every other type waits for the office.
ALTER TABLE payers
    ADD COLUMN notes    TEXT  NOT NULL DEFAULT '',
    ADD COLUMN contacts JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(contacts) = 'array');

DO $$
DECLARE
    budget TEXT;
BEGIN
    FOREACH budget IN ARRAY ARRAY['entlastung', 'verhinderung', 'umwandlung'] LOOP
        EXECUTE format($f$
            ALTER TABLE payers
                ADD COLUMN %1$s_payment      TEXT NOT NULL DEFAULT '' CHECK (%1$s_payment IN ('', 'self', 'other', 'none')),
                ADD COLUMN %1$s_recipient_id UUID,
                ADD COLUMN %1$s_dispatch     TEXT NOT NULL DEFAULT 'post' CHECK (%1$s_dispatch IN ('email', 'post')),
                ADD CONSTRAINT payers_%1$s_recipient CHECK (
                    (%1$s_payment = 'other') = (%1$s_recipient_id IS NOT NULL) AND %1$s_recipient_id IS DISTINCT FROM id),
                ADD CONSTRAINT payers_%1$s_recipient_fk FOREIGN KEY (tenant_id, %1$s_recipient_id)
                    REFERENCES payers (tenant_id, id)
        $f$, budget);
        EXECUTE format('CREATE INDEX payers_%1$s_recipient_idx ON payers (tenant_id, %1$s_recipient_id)
                        WHERE %1$s_recipient_id IS NOT NULL', budget);
        EXECUTE format($f$UPDATE payers SET %1$s_payment = 'self' WHERE type = 'pflegekasse'$f$, budget);
    END LOOP;
END
$$;
