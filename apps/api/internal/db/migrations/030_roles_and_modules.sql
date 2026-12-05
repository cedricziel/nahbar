-- Roles as permission bundles, several roles per login, and modules a tenant
-- switches off. Additive only: the previous image keeps running against this
-- schema. It still reads users.role through lookup_login and lookup_api_key,
-- which from now on refuse a login whose roles do not include that legacy role,
-- so a rolled-back image never grants more than this version does.

-- System role keys need no row here; they live in the code catalog.
CREATE TABLE IF NOT EXISTS roles (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    key         TEXT NOT NULL CHECK (key ~ '^[a-z][a-z0-9_-]{1,39}$'
                                     AND key NOT IN ('buero', 'pdl', 'teamleitung', 'betreuungskraft', 'kunde')),
    name        TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    kind        TEXT NOT NULL CHECK (kind IN ('personal', 'kunde')),
    -- Grants as "<permission>" or "<permission>:<scope>"; the API validates them against the catalog.
    permissions TEXT[] NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT roles_tenant_key_key UNIQUE (tenant_id, key)
);

CREATE TABLE IF NOT EXISTS user_roles (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id    UUID NOT NULL,
    role_key   TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT user_roles_user_fk FOREIGN KEY (tenant_id, user_id) REFERENCES users (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT user_roles_user_role_key UNIQUE (user_id, role_key)
);

-- A role key is a system role or a role of the login's tenant.
CREATE OR REPLACE FUNCTION user_roles_check_key()
RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    IF NEW.role_key NOT IN ('buero', 'pdl', 'teamleitung', 'betreuungskraft', 'kunde')
       AND NOT EXISTS (SELECT 1 FROM roles r WHERE r.tenant_id = NEW.tenant_id AND r.key = NEW.role_key) THEN
        RAISE EXCEPTION 'unknown role %', NEW.role_key USING ERRCODE = 'foreign_key_violation';
    END IF;
    RETURN NEW;
END;
$$;
DROP TRIGGER IF EXISTS user_roles_check_key ON user_roles;
CREATE TRIGGER user_roles_check_key BEFORE INSERT OR UPDATE ON user_roles
    FOR EACH ROW EXECUTE FUNCTION user_roles_check_key();

GRANT SELECT, INSERT, UPDATE, DELETE ON roles, user_roles TO matthias_app;

ALTER TABLE roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE roles FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON roles;
CREATE POLICY tenant_isolation ON roles
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

ALTER TABLE user_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_roles FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON user_roles;
CREATE POLICY tenant_isolation ON user_roles
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('roles', 'role');
SELECT track_entity('user_roles', 'user_role');

-- Modules the tenant switched off. A module missing here is on unless one of
-- its prerequisites is off.
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS disabled_modules TEXT[] NOT NULL DEFAULT '{}';
GRANT UPDATE (disabled_modules) ON tenants TO matthias_app;

-- The system role that matches a legacy users.role value.
CREATE OR REPLACE FUNCTION legacy_role_key(p_role TEXT)
RETURNS TEXT
LANGUAGE sql
IMMUTABLE
AS $$
    SELECT CASE p_role
        WHEN 'office' THEN 'buero'
        WHEN 'pdl' THEN 'pdl'
        WHEN 'teamlead' THEN 'teamleitung'
        WHEN 'field' THEN 'betreuungskraft'
        WHEN 'client' THEN 'kunde'
    END;
$$;

-- A login's roles follow its legacy role: a new login holds the matching
-- system role, and a change of users.role replaces its roles with it. This
-- keeps logins that the previous image creates or changes able to sign in.
CREATE OR REPLACE FUNCTION users_default_role()
RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF OLD.role IS NOT DISTINCT FROM NEW.role THEN
            RETURN NEW;
        END IF;
        DELETE FROM user_roles WHERE user_id = NEW.id;
    END IF;
    INSERT INTO user_roles (tenant_id, user_id, role_key)
    VALUES (NEW.tenant_id, NEW.id, legacy_role_key(NEW.role))
    ON CONFLICT DO NOTHING;
    RETURN NEW;
END;
$$;
DROP TRIGGER IF EXISTS users_default_role ON users;
CREATE TRIGGER users_default_role AFTER INSERT OR UPDATE OF role ON users
    FOR EACH ROW EXECUTE FUNCTION users_default_role();

INSERT INTO user_roles (tenant_id, user_id, role_key)
SELECT tenant_id, id, legacy_role_key(role) FROM users
ON CONFLICT DO NOTHING;

-- Whether the legacy role is one of the login's roles, so that what the
-- previous image grants from users.role stays within what this version grants.
-- A login whose roles leave out its legacy role is locked out of that image.
CREATE OR REPLACE FUNCTION legacy_role_held(p_user_id UUID, p_role TEXT)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
SET search_path = public, pg_temp
AS $$
    SELECT EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = p_user_id AND ur.role_key = legacy_role_key(p_role));
$$;
REVOKE ALL ON FUNCTION legacy_role_held(UUID, TEXT) FROM PUBLIC;

-- The legacy lookups keep their signatures for the previous image and fail
-- closed for logins it cannot represent.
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
SET search_path = public, pg_temp
AS $$
    SELECT u.id, u.tenant_id, t.name, u.name, u.email, u.role, u.team,
           COALESCE(u.employee_id::text, ''), COALESCE(u.client_id::text, ''),
           u.password_hash, u.token_version
    FROM users u JOIN tenants t ON t.id = u.tenant_id
    WHERE lower(u.email) = lower(p_email) AND user_can_sign_in(u.id) AND legacy_role_held(u.id, u.role);
$$;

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
SET search_path = public, pg_temp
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
      AND legacy_role_held(u.id, u.role)
    LIMIT 1;
$$;

CREATE OR REPLACE FUNCTION lookup_oauth_token(p_hash TEXT, p_resource TEXT)
RETURNS TABLE (
    grant_id    UUID,
    tenant_id   UUID,
    user_id     UUID,
    name        TEXT,
    email       TEXT,
    role        TEXT,
    team        TEXT,
    tenant_name TEXT,
    employee_id TEXT,
    client_id   TEXT
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT g.id, g.tenant_id, u.id, u.name, u.email, u.role, u.team, t.name,
           COALESCE(u.employee_id::text, ''), COALESCE(u.client_id::text, '')
    FROM oauth_tokens k
    JOIN oauth_grants g ON g.id = k.grant_id
    JOIN users u ON u.id = g.user_id
    JOIN tenants t ON t.id = g.tenant_id
    WHERE k.token_hash = p_hash
      AND k.kind = 'access'
      AND k.expires_at > now()
      AND g.revoked_at IS NULL
      AND g.resource = p_resource
      AND user_can_sign_in(u.id)
      AND legacy_role_held(u.id, u.role)
    LIMIT 1;
$$;

-- The lookups of this version return the login's role keys instead of a role.
CREATE OR REPLACE FUNCTION lookup_login_roles(p_email TEXT)
RETURNS TABLE (
    user_id       UUID,
    tenant_id     UUID,
    tenant_name   TEXT,
    name          TEXT,
    email         TEXT,
    role_keys     TEXT[],
    team          TEXT,
    employee_id   TEXT,
    client_id     TEXT,
    password_hash TEXT,
    token_version INT
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT u.id, u.tenant_id, t.name, u.name, u.email,
           ARRAY(SELECT ur.role_key FROM user_roles ur WHERE ur.user_id = u.id ORDER BY ur.role_key),
           u.team, COALESCE(u.employee_id::text, ''), COALESCE(u.client_id::text, ''),
           u.password_hash, u.token_version
    FROM users u JOIN tenants t ON t.id = u.tenant_id
    WHERE lower(u.email) = lower(p_email) AND user_can_sign_in(u.id);
$$;
REVOKE ALL ON FUNCTION lookup_login_roles(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lookup_login_roles(TEXT) TO matthias_app;

CREATE OR REPLACE FUNCTION lookup_api_key_roles(p_hash TEXT)
RETURNS TABLE (
    key_id        UUID,
    tenant_id     UUID,
    user_id       UUID,
    name          TEXT,
    email         TEXT,
    role_keys     TEXT[],
    team          TEXT,
    tenant_name   TEXT,
    employee_id   TEXT,
    client_id     TEXT,
    allowed_cidrs TEXT[]
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT k.id, k.tenant_id, u.id, u.name, u.email,
           ARRAY(SELECT ur.role_key FROM user_roles ur WHERE ur.user_id = u.id ORDER BY ur.role_key),
           u.team, t.name, COALESCE(u.employee_id::text, ''), COALESCE(u.client_id::text, ''),
           k.allowed_cidrs
    FROM api_keys k
    JOIN users u ON u.id = k.user_id
    JOIN tenants t ON t.id = k.tenant_id
    WHERE k.key_hash = p_hash
      AND (k.expires_at IS NULL OR k.expires_at > now())
      AND user_can_sign_in(u.id)
    LIMIT 1;
$$;
REVOKE ALL ON FUNCTION lookup_api_key_roles(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lookup_api_key_roles(TEXT) TO matthias_app;

CREATE OR REPLACE FUNCTION lookup_oauth_token_roles(p_hash TEXT, p_resource TEXT)
RETURNS TABLE (
    grant_id    UUID,
    tenant_id   UUID,
    user_id     UUID,
    name        TEXT,
    email       TEXT,
    role_keys   TEXT[],
    team        TEXT,
    tenant_name TEXT,
    employee_id TEXT,
    client_id   TEXT
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT g.id, g.tenant_id, u.id, u.name, u.email,
           ARRAY(SELECT ur.role_key FROM user_roles ur WHERE ur.user_id = u.id ORDER BY ur.role_key),
           u.team, t.name, COALESCE(u.employee_id::text, ''), COALESCE(u.client_id::text, '')
    FROM oauth_tokens k
    JOIN oauth_grants g ON g.id = k.grant_id
    JOIN users u ON u.id = g.user_id
    JOIN tenants t ON t.id = g.tenant_id
    WHERE k.token_hash = p_hash
      AND k.kind = 'access'
      AND k.expires_at > now()
      AND g.revoked_at IS NULL
      AND g.resource = p_resource
      AND user_can_sign_in(u.id)
    LIMIT 1;
$$;
REVOKE ALL ON FUNCTION lookup_oauth_token_roles(TEXT, TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lookup_oauth_token_roles(TEXT, TEXT) TO matthias_app;

-- What a login may do in a request, read in the statement that checks its
-- session: the token version, its roles with the names and grants of its own
-- roles (NULL for system roles, which the code catalog describes), and the
-- modules the tenant switched off. No row when the login may not sign in.
CREATE OR REPLACE FUNCTION session_access(p_user_id UUID, p_tenant_id UUID)
RETURNS TABLE (
    token_version    INT,
    role_keys        TEXT[],
    role_names       TEXT[],
    custom_grants    TEXT[],
    disabled_modules TEXT[]
)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT u.token_version,
           ARRAY(SELECT ur.role_key FROM user_roles ur WHERE ur.user_id = u.id ORDER BY ur.role_key),
           ARRAY(SELECT r.name FROM user_roles ur LEFT JOIN roles r ON r.tenant_id = ur.tenant_id AND r.key = ur.role_key
                 WHERE ur.user_id = u.id ORDER BY ur.role_key),
           ARRAY(SELECT DISTINCT g FROM user_roles ur JOIN roles r ON r.tenant_id = ur.tenant_id AND r.key = ur.role_key,
                 unnest(r.permissions) g WHERE ur.user_id = u.id),
           t.disabled_modules
    FROM users u JOIN tenants t ON t.id = u.tenant_id
    WHERE u.id = p_user_id AND u.tenant_id = p_tenant_id AND user_can_sign_in(u.id);
$$;
REVOKE ALL ON FUNCTION session_access(UUID, UUID) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION session_access(UUID, UUID) TO matthias_app;

-- Tokens of this version carry no role and are signed with a key of their
-- own; every login signs in again.
UPDATE users SET token_version = token_version + 1;
