-- Cancellations with time and caller, and notices in the app (openspec changes
-- "einsatzkorrekturen" and "hinweise-in-der-app"). visits stays tracked by
-- track_entity, so the new columns enter the change history on their own.

-- When the cancellation reached the service and who made it: the client, the
-- service, or "absence" when a planned absence of the client suspended the
-- visit. short_notice stays the stored result of the rule "client cancels on
-- the day of the visit"; only a client cancellation that carries it is billed.
ALTER TABLE visits
    ADD COLUMN IF NOT EXISTS cancelled_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS cancelled_by TEXT NOT NULL DEFAULT ''
        CHECK (cancelled_by IN ('', 'client', 'service', 'absence'));

-- A notice is a short-lived delivery, not a record of the business: reading it
-- must not fill the change history.
INSERT INTO history_exempt_tables (table_name, reason)
VALUES ('notices', 'short-lived deliveries with their own retention of 30 and 90 days')
ON CONFLICT (table_name) DO NOTHING;

-- A notice for one login. The text names client, day and time but never a
-- reason, which may be a health datum. Read notices are deleted after 30 days,
-- unread ones after 90 (retention.Purge).
CREATE TABLE IF NOT EXISTS notices (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL,
    kind       TEXT NOT NULL,
    text       TEXT NOT NULL,
    visit_id   UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at    TIMESTAMPTZ,
    CONSTRAINT notices_user_fk FOREIGN KEY (tenant_id, user_id)
        REFERENCES users (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT notices_visit_fk FOREIGN KEY (tenant_id, visit_id)
        REFERENCES visits (tenant_id, id) ON DELETE SET NULL (visit_id)
);
CREATE INDEX IF NOT EXISTS notices_user_idx ON notices (tenant_id, user_id, created_at DESC);

GRANT SELECT, INSERT, UPDATE, DELETE ON notices TO matthias_app;

ALTER TABLE notices ENABLE ROW LEVEL SECURITY;
ALTER TABLE notices FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON notices;
CREATE POLICY tenant_isolation ON notices
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);
