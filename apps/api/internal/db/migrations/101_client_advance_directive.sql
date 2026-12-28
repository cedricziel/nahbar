-- Patientenverfügung im Erstgespräch (openspec capability "erstgespraech").
--
-- Whether the client has an advance directive and where it is kept, never the
-- document. Health data (Art. 9 DSGVO) like health_notes: the clients table is
-- tracked, and the erasure empties both columns there too (internal/erasure).
ALTER TABLE clients
    ADD COLUMN advance_directive       TEXT NOT NULL DEFAULT 'unknown' CHECK (advance_directive IN ('unknown', 'no', 'yes')),
    ADD COLUMN advance_directive_place TEXT NOT NULL DEFAULT '' CHECK (char_length(advance_directive_place) <= 200),
    ADD CONSTRAINT clients_advance_directive_place_only_if_yes
        CHECK (advance_directive = 'yes' OR advance_directive_place = '');
