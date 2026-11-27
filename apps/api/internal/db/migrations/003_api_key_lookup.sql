-- API keys must be resolvable before a tenant context exists. Keep RLS on the
-- table and expose only this narrow, hash-based lookup as SECURITY DEFINER.
CREATE OR REPLACE FUNCTION lookup_api_key(p_hash TEXT)
RETURNS TABLE (
    key_id      UUID,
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
SECURITY DEFINER
SET search_path = public
AS $$
    SELECT k.id, k.tenant_id, u.id, u.name, u.email, u.role, u.team, t.name,
           COALESCE(u.employee_id::text, ''), COALESCE(u.client_id::text, '')
    FROM api_keys k
    JOIN users u ON u.id = k.user_id
    JOIN tenants t ON t.id = k.tenant_id
    WHERE k.key_hash = p_hash
      AND (k.expires_at IS NULL OR k.expires_at > now())
    LIMIT 1;
$$;

REVOKE ALL ON FUNCTION lookup_api_key(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lookup_api_key(TEXT) TO matthias_app;
