-- OAuth 2.1 authorization server for the MCP endpoint: dynamically registered
-- public clients, the grants users give them, and the one-time codes and
-- opaque tokens issued under a grant. Codes and tokens are stored as SHA-256
-- hashes only.

-- Registration happens before any tenant or user is known, so clients are
-- global. They hold only what the client declared about itself.
CREATE TABLE IF NOT EXISTS oauth_clients (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    client_name   TEXT NOT NULL,
    redirect_uris TEXT[] NOT NULL,
    client_uri    TEXT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Set when a code is issued for the client; a later clean-up job can drop
    -- clients that never got that far.
    last_used_at  TIMESTAMPTZ
);
GRANT SELECT, INSERT, UPDATE ON oauth_clients TO matthias_app;

-- One grant per consent. It is the family of refresh tokens issued from it and
-- the unit users see and revoke. A revoked grant stays as a row so the audit
-- trail can still name it.
CREATE TABLE IF NOT EXISTS oauth_grants (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id       UUID NOT NULL,
    client_id     UUID NOT NULL REFERENCES oauth_clients(id) ON DELETE CASCADE,
    -- The audience of every access token of this grant.
    resource      TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- NULL until the code was exchanged: a grant nobody redeemed is not listed.
    activated_at  TIMESTAMPTZ,
    last_used_at  TIMESTAMPTZ,
    revoked_at    TIMESTAMPTZ,
    revoked_reason TEXT,
    -- Composite keys, as in 011: a grant can only name a user of its own tenant.
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, user_id) REFERENCES users (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS oauth_grants_tenant_idx ON oauth_grants (tenant_id, created_at DESC);
CREATE INDEX IF NOT EXISTS oauth_grants_user_idx ON oauth_grants (user_id);

CREATE TABLE IF NOT EXISTS oauth_codes (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    grant_id       UUID NOT NULL,
    code_hash      TEXT NOT NULL UNIQUE,
    redirect_uri   TEXT NOT NULL,
    code_challenge TEXT NOT NULL,
    expires_at     TIMESTAMPTZ NOT NULL,
    used_at        TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, grant_id) REFERENCES oauth_grants (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS oauth_codes_grant_idx ON oauth_codes (grant_id);

CREATE TABLE IF NOT EXISTS oauth_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    grant_id   UUID NOT NULL,
    kind       TEXT NOT NULL CHECK (kind IN ('access', 'refresh')),
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    -- Set on a refresh token when it is rotated; presenting it again is reuse.
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (tenant_id, grant_id) REFERENCES oauth_grants (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS oauth_tokens_grant_idx ON oauth_tokens (grant_id);

GRANT SELECT, INSERT, UPDATE, DELETE ON oauth_grants, oauth_codes, oauth_tokens TO matthias_app;

ALTER TABLE oauth_grants ENABLE ROW LEVEL SECURITY;
ALTER TABLE oauth_grants FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON oauth_grants;
CREATE POLICY tenant_isolation ON oauth_grants
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

ALTER TABLE oauth_codes ENABLE ROW LEVEL SECURITY;
ALTER TABLE oauth_codes FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON oauth_codes;
CREATE POLICY tenant_isolation ON oauth_codes
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

ALTER TABLE oauth_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE oauth_tokens FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON oauth_tokens;
CREATE POLICY tenant_isolation ON oauth_tokens
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- /oauth/token and /oauth/revoke know a code or token but not its tenant.
-- This narrow lookup returns the tenant of a code or token hash so the caller
-- can set the tenant context and continue under row-level security.
CREATE OR REPLACE FUNCTION oauth_token_tenant(p_hash TEXT)
RETURNS UUID
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public
AS $$
    SELECT tenant_id FROM oauth_tokens WHERE token_hash = p_hash
    UNION ALL
    SELECT tenant_id FROM oauth_codes WHERE code_hash = p_hash
    LIMIT 1;
$$;
REVOKE ALL ON FUNCTION oauth_token_tenant(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION oauth_token_tenant(TEXT) TO matthias_app;

-- Resolves an OAuth access token on /mcp, like lookup_api_key does for keys.
-- The token must be unexpired, its grant unrevoked and bound to p_resource,
-- and the user must still be able to sign in. The role is read from the user
-- row, so a role change applies at once.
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
SET search_path = public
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
    LIMIT 1;
$$;
REVOKE ALL ON FUNCTION lookup_oauth_token(TEXT, TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lookup_oauth_token(TEXT, TEXT) TO matthias_app;
