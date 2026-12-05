-- OAuth tables that 024_oauth created alongside the change history.
--
-- Grants are consents a user gives and revokes; they are worth a history.
-- last_used_at changes with every token refresh and would only add noise.
-- Codes and tokens are short-lived secrets and stay exempt.
SELECT track_entity('oauth_grants', 'oauth_grant', 'last_used_at');

-- Without pg_temp last, a temporary table could shadow the tables these
-- owner-privileged functions read.
ALTER FUNCTION oauth_token_tenant(TEXT) SET search_path = public, pg_temp;
ALTER FUNCTION lookup_oauth_token(TEXT, TEXT) SET search_path = public, pg_temp;
