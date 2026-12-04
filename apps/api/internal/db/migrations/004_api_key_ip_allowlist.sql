-- Optional per-key IP allow-list (CIDR strings, normalised by the API).
-- An empty array means the key works from any address.
ALTER TABLE api_keys ADD COLUMN IF NOT EXISTS allowed_cidrs TEXT[] NOT NULL DEFAULT '{}';

-- The result type changes, so the function has to be replaced, not altered.
DROP FUNCTION IF EXISTS lookup_api_key(TEXT);
CREATE FUNCTION lookup_api_key(p_hash TEXT)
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
    LIMIT 1;
$$;

REVOKE ALL ON FUNCTION lookup_api_key(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lookup_api_key(TEXT) TO matthias_app;
