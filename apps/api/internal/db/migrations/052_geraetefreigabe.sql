-- Device approval (openspec change "geraetefreigabe"): a staff login signs in
-- only on devices the tenant approved, once the office switched the duty on.
-- The duty starts off for every tenant, so logins and sessions work as before
-- until somebody turns it on. Additive only: the previous image ignores both.
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS device_approval BOOLEAN NOT NULL DEFAULT false;
GRANT UPDATE (device_approval) ON tenants TO matthias_app;

-- One row per login and device. The app sends a random device key; only its
-- hash is stored. The name is what the person called the device. A removed
-- device asks for approval again when it signs in; a rejected one stays out.
CREATE TABLE IF NOT EXISTS user_devices (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id       UUID NOT NULL,
    key_hash      TEXT NOT NULL,
    name          TEXT NOT NULL DEFAULT '' CHECK (char_length(name) <= 80),
    status        TEXT NOT NULL CHECK (status IN ('pending', 'approved', 'rejected', 'removed')),
    requested_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at    TIMESTAMPTZ,
    decided_by    UUID,
    last_login_at TIMESTAMPTZ,
    CONSTRAINT user_devices_user_fk FOREIGN KEY (tenant_id, user_id)
        REFERENCES users (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT user_devices_decided_by_fk FOREIGN KEY (tenant_id, decided_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (decided_by),
    CONSTRAINT user_devices_user_key UNIQUE (user_id, key_hash)
);
CREATE INDEX IF NOT EXISTS user_devices_pending_idx ON user_devices (tenant_id) WHERE status = 'pending';

GRANT SELECT, INSERT, UPDATE ON user_devices TO matthias_app;

ALTER TABLE user_devices ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_devices FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_devices;
CREATE POLICY tenant_isolation ON user_devices
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);
