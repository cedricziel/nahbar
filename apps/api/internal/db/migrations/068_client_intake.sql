-- Angaben aus dem Erstgespräch (openspec change "kunden-erstgespraech").
--
-- Matthias' Checkliste Erstgespräch lives on the client: the e-mail for
-- invoices, the way to the house, whether an outpatient care service is
-- already there, the GP, what is to be done, agreements, health notes, where
-- the client heard of the service and the kind of insurance. Chosen list
-- entries are stored as text, not as a reference, so renaming or removing an
-- entry later leaves what was chosen at the interview as it was.
--
-- health_notes, health_note, gp_name and gp_phone are health data
-- (Art. 9 DSGVO). The clients table is tracked by record_entity_change, so
-- every column enters the change history on its own; the erasure empties
-- them there too (internal/erasure).
ALTER TABLE clients
    ADD COLUMN billing_email           TEXT  NOT NULL DEFAULT '' CHECK (char_length(billing_email) <= 254),
    ADD COLUMN directions              TEXT  NOT NULL DEFAULT '' CHECK (char_length(directions) <= 1000),
    ADD COLUMN home_care_service       TEXT  NOT NULL DEFAULT 'unknown' CHECK (home_care_service IN ('unknown', 'no', 'yes')),
    ADD COLUMN home_care_service_name  TEXT  NOT NULL DEFAULT '' CHECK (char_length(home_care_service_name) <= 200),
    ADD COLUMN gp_name                 TEXT  NOT NULL DEFAULT '' CHECK (char_length(gp_name) <= 200),
    ADD COLUMN gp_phone                TEXT  NOT NULL DEFAULT '' CHECK (char_length(gp_phone) <= 50),
    ADD COLUMN tasks                   JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(tasks) = 'array' AND jsonb_array_length(tasks) <= 30),
    ADD COLUMN tasks_note              TEXT  NOT NULL DEFAULT '' CHECK (char_length(tasks_note) <= 1000),
    ADD COLUMN agreements              TEXT  NOT NULL DEFAULT '' CHECK (char_length(agreements) <= 2000),
    ADD COLUMN health_notes            JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(health_notes) = 'array' AND jsonb_array_length(health_notes) <= 30),
    ADD COLUMN health_note             TEXT  NOT NULL DEFAULT '' CHECK (char_length(health_note) <= 2000),
    ADD COLUMN referral                TEXT  NOT NULL DEFAULT '' CHECK (char_length(referral) <= 200),
    ADD COLUMN referral_note           TEXT  NOT NULL DEFAULT '' CHECK (char_length(referral_note) <= 200),
    ADD COLUMN insurance_kind          TEXT  NOT NULL DEFAULT '' CHECK (insurance_kind IN ('', 'statutory', 'private')),
    ADD CONSTRAINT clients_home_care_service_name_only_if_yes
        CHECK (home_care_service = 'yes' OR home_care_service_name = '');

-- The three lists a tenant keeps: tasks, health notes and where clients heard
-- of the service. They hold no personal data and stay when a client is erased.
CREATE TABLE client_choice_lists (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind       TEXT        NOT NULL CHECK (kind IN ('task', 'health', 'referral')),
    label      TEXT        NOT NULL CHECK (btrim(label) <> '' AND char_length(label) <= 200),
    position   INTEGER     NOT NULL DEFAULT 0,
    active     BOOLEAN     NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX client_choice_lists_label_idx ON client_choice_lists (tenant_id, kind, lower(label));
CREATE INDEX client_choice_lists_order_idx ON client_choice_lists (tenant_id, kind, position);

GRANT SELECT, INSERT, UPDATE, DELETE ON client_choice_lists TO matthias_app;

ALTER TABLE client_choice_lists ENABLE ROW LEVEL SECURITY;
ALTER TABLE client_choice_lists FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON client_choice_lists
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- The defaults of a tenant. A tenant that already has an entry of a list
-- keeps its list; a second run adds nothing.
CREATE OR REPLACE FUNCTION seed_client_choice_defaults(p_tenant UUID) RETURNS VOID
LANGUAGE sql
AS $$
    INSERT INTO client_choice_lists (tenant_id, kind, label, position)
    SELECT p_tenant, d.kind, d.label, d.position
    FROM (VALUES
        ('task', 'Saugen', 1), ('task', 'Wischen', 2), ('task', 'Bad', 3), ('task', 'Fenster', 4), ('task', 'Küche', 5),
        ('health', 'insulinpflichtig / Unterzuckerung möglich', 1), ('health', 'immobil', 2), ('health', 'dement', 3),
        ('referral', 'Pflegekasse', 1), ('referral', 'Pflegeberatung', 2), ('referral', 'Hausarzt', 3),
        ('referral', 'Angehörige oder Bekannte', 4), ('referral', 'Internet', 5), ('referral', 'Zeitung', 6),
        ('referral', 'Sonstiges', 7)
    ) AS d (kind, label, position)
    WHERE NOT EXISTS (SELECT 1 FROM client_choice_lists l WHERE l.tenant_id = p_tenant AND l.kind = d.kind)
$$;
REVOKE ALL ON FUNCTION seed_client_choice_defaults(UUID) FROM PUBLIC;

-- Every tenant created from now on starts with them, whichever way it is
-- set up (tenant administration, demo seed, tests).
CREATE OR REPLACE FUNCTION tenant_client_choice_defaults() RETURNS trigger
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    PERFORM seed_client_choice_defaults(NEW.id);
    RETURN NULL;
END;
$$;
REVOKE ALL ON FUNCTION tenant_client_choice_defaults() FROM PUBLIC;

CREATE TRIGGER client_choice_defaults AFTER INSERT ON tenants
    FOR EACH ROW EXECUTE FUNCTION tenant_client_choice_defaults();

-- Existing tenants get them now. Nobody chose these entries, so they stay out
-- of the change history.
ALTER TABLE client_choice_lists DISABLE TRIGGER entity_change;
SELECT seed_client_choice_defaults(id) FROM tenants;
ALTER TABLE client_choice_lists ENABLE TRIGGER entity_change;
