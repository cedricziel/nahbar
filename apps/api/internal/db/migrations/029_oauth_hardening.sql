-- Hardening of the OAuth tables after review: registered grant types, single
-- use of the consent ticket, a password change that ends OAuth access, and the
-- delete right the retention job needs for clients nobody used.

-- What the client declared at registration. Refresh tokens are only issued to
-- a client that registered refresh_token (or left grant_types out, which
-- registers both).
ALTER TABLE oauth_clients ADD COLUMN IF NOT EXISTS grant_types TEXT[] NOT NULL
    DEFAULT ARRAY['authorization_code', 'refresh_token'];

-- The id of the consent ticket a grant was created from. A ticket can be
-- redeemed once, because the second insert hits this unique index.
ALTER TABLE oauth_grants ADD COLUMN IF NOT EXISTS ticket_id TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS oauth_grants_ticket_idx ON oauth_grants (ticket_id) WHERE ticket_id IS NOT NULL;

-- Retention deletes registrations that were never used to authorize anyone.
GRANT DELETE ON oauth_clients TO matthias_app;

-- A new password (own change, reset link, redemption) ends every grant of the
-- user: whoever held the old password or an app that came with it must not
-- keep access. Roles and activation are not part of this: a role change
-- applies to existing grants at once, and a deactivated user is already
-- refused by lookup_oauth_token and by refresh. Done in the database, next
-- to the token_version bump of users_revoke_tokens, so no code path forgets it.
CREATE OR REPLACE FUNCTION users_revoke_oauth_grants()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    IF NEW.password_hash IS DISTINCT FROM OLD.password_hash THEN
        WITH revoked AS (
            UPDATE oauth_grants SET revoked_at = now(), revoked_reason = 'password_changed'
            WHERE user_id = NEW.id AND revoked_at IS NULL
            RETURNING id
        ), tokens AS (
            DELETE FROM oauth_tokens WHERE grant_id IN (SELECT id FROM revoked)
        ), codes AS (
            DELETE FROM oauth_codes WHERE grant_id IN (SELECT id FROM revoked)
        )
        INSERT INTO audit_log (tenant_id, user_id, oauth_grant_id, role, action, entity, entity_id, after)
        SELECT NEW.tenant_id, NEW.id, id, NEW.role, 'oauth.revoke', 'oauth_grant', id,
               jsonb_build_object('reason', 'password_changed')
        FROM revoked;
    END IF;
    RETURN NEW;
END;
$$;
REVOKE ALL ON FUNCTION users_revoke_oauth_grants() FROM PUBLIC;
DROP TRIGGER IF EXISTS users_revoke_oauth_grants ON users;
CREATE TRIGGER users_revoke_oauth_grants AFTER UPDATE OF password_hash ON users
    FOR EACH ROW EXECUTE FUNCTION users_revoke_oauth_grants();
