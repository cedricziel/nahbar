-- User management (#135): sessions can be revoked, and users get row-level
-- security like the business tables.

-- Login is by email alone, so an address must identify exactly one user.
DROP INDEX IF EXISTS users_email_idx;
CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (lower(email));

-- A new login has no password until its owner redeems the invitation.
ALTER TABLE users ALTER COLUMN password_hash DROP NOT NULL;
-- Every JWT carries the version it was issued for; bumping it revokes them all.
ALTER TABLE users ADD COLUMN IF NOT EXISTS token_version INT NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_changed_at TIMESTAMPTZ;

-- The app may create logins and change their state, never move them to
-- another tenant or rename their address.
GRANT INSERT ON users TO matthias_app;
GRANT UPDATE (password_hash, role, active, password_changed_at) ON users TO matthias_app;

-- A change of role, state or password revokes every token of the login, so
-- no code path can forget it.
CREATE OR REPLACE FUNCTION users_revoke_tokens()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.role IS DISTINCT FROM OLD.role OR NEW.active IS DISTINCT FROM OLD.active
       OR NEW.password_hash IS DISTINCT FROM OLD.password_hash THEN
        NEW.token_version := OLD.token_version + 1;
    END IF;
    RETURN NEW;
END;
$$;
DROP TRIGGER IF EXISTS users_revoke_tokens ON users;
CREATE TRIGGER users_revoke_tokens BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION users_revoke_tokens();

ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE users FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON users;
CREATE POLICY tenant_isolation ON users
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- A user may sign in while the login is active and, for staff, until the
-- end of the exit date (Europe/Berlin).
CREATE OR REPLACE FUNCTION user_can_sign_in(p_user_id UUID)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
SET search_path = public
AS $$
    SELECT EXISTS (
        SELECT 1 FROM users u
        LEFT JOIN employees e ON e.id = u.employee_id
        WHERE u.id = p_user_id AND u.active
          AND (e.exit_date IS NULL OR e.exit_date >= (now() AT TIME ZONE 'Europe/Berlin')::date)
    );
$$;
REVOKE ALL ON FUNCTION user_can_sign_in(UUID) FROM PUBLIC;

-- Login runs before a tenant context exists, so it resolves the address
-- through this narrow SECURITY DEFINER lookup.
CREATE OR REPLACE FUNCTION lookup_login(p_email TEXT)
RETURNS TABLE (
    user_id       UUID,
    tenant_id     UUID,
    tenant_name   TEXT,
    name          TEXT,
    email         TEXT,
    role          TEXT,
    team          TEXT,
    employee_id   TEXT,
    client_id     TEXT,
    password_hash TEXT,
    token_version INT
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public
AS $$
    SELECT u.id, u.tenant_id, t.name, u.name, u.email, u.role, u.team,
           COALESCE(u.employee_id::text, ''), COALESCE(u.client_id::text, ''),
           u.password_hash, u.token_version
    FROM users u JOIN tenants t ON t.id = u.tenant_id
    WHERE lower(u.email) = lower(p_email) AND user_can_sign_in(u.id);
$$;
REVOKE ALL ON FUNCTION lookup_login(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lookup_login(TEXT) TO matthias_app;

-- The current token version of a user who may still sign in, NULL otherwise.
-- Checked on every request that carries a JWT, in the same statement that
-- sets the tenant context.
CREATE OR REPLACE FUNCTION session_token_version(p_user_id UUID, p_tenant_id UUID)
RETURNS INT
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public
AS $$
    SELECT u.token_version FROM users u
    WHERE u.id = p_user_id AND u.tenant_id = p_tenant_id AND user_can_sign_in(u.id);
$$;
REVOKE ALL ON FUNCTION session_token_version(UUID, UUID) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION session_token_version(UUID, UUID) TO matthias_app;

-- API keys of blocked or departed users stop working as well.
CREATE OR REPLACE FUNCTION lookup_api_key(p_hash TEXT)
RETURNS TABLE (
    key_id        UUID,
    tenant_id     UUID,
    user_id       UUID,
    name          TEXT,
    email         TEXT,
    role          TEXT,
    team          TEXT,
    tenant_name   TEXT,
    employee_id   TEXT,
    client_id     TEXT,
    allowed_cidrs TEXT[]
)
LANGUAGE sql
SECURITY DEFINER
SET search_path = public
AS $$
    SELECT k.id, k.tenant_id, u.id, u.name, u.email, u.role, u.team, t.name,
           COALESCE(u.employee_id::text, ''), COALESCE(u.client_id::text, ''),
           k.allowed_cidrs
    FROM api_keys k
    JOIN users u ON u.id = k.user_id
    JOIN tenants t ON t.id = k.tenant_id
    WHERE k.key_hash = p_hash
      AND (k.expires_at IS NULL OR k.expires_at > now())
      AND user_can_sign_in(u.id)
    LIMIT 1;
$$;
