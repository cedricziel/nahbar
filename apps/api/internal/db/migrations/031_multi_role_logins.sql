-- Several roles per login. users.role stays as a mirror for the previous
-- image: this version writes the legacy role that image may grant (see
-- legacy_role_held in 030) after every change of a login's roles.

-- users_default_role from 030 replaces a login's roles whenever users.role
-- changes, so that the previous image's role changes carry over. This
-- version writes users.role only as the mirror of roles it has just set, and
-- marks that write with SET LOCAL app.role_mirror = 'on'. The trigger then
-- leaves the roles alone, also for a new login, whose roles the API inserts
-- itself. A write without the setting, as the previous image makes it, still
-- replaces the roles.
CREATE OR REPLACE FUNCTION users_default_role()
RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    IF current_setting('app.role_mirror', true) = 'on' THEN
        RETURN NEW;
    END IF;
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

-- A change of a login's roles revokes its tokens, like a change of
-- users.role does in users_revoke_tokens. The app may not write
-- token_version, so the function runs as its owner and only ever counts up.
CREATE OR REPLACE FUNCTION user_roles_revoke_tokens()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    UPDATE users SET token_version = token_version + 1
    WHERE id IN (SELECT user_id FROM changed);
    RETURN NULL;
END;
$$;
REVOKE ALL ON FUNCTION user_roles_revoke_tokens() FROM PUBLIC;
DROP TRIGGER IF EXISTS user_roles_revoke_tokens_insert ON user_roles;
CREATE TRIGGER user_roles_revoke_tokens_insert AFTER INSERT ON user_roles
    REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION user_roles_revoke_tokens();
DROP TRIGGER IF EXISTS user_roles_revoke_tokens_delete ON user_roles;
CREATE TRIGGER user_roles_revoke_tokens_delete AFTER DELETE ON user_roles
    REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION user_roles_revoke_tokens();
DROP TRIGGER IF EXISTS user_roles_revoke_tokens_update ON user_roles;
CREATE TRIGGER user_roles_revoke_tokens_update AFTER UPDATE ON user_roles
    REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION user_roles_revoke_tokens();

-- An own role is locked while a login gets it, so a concurrent delete of the
-- role waits instead of leaving the login with a role that is gone.
CREATE OR REPLACE FUNCTION user_roles_check_key()
RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    IF NEW.role_key IN ('buero', 'pdl', 'teamleitung', 'betreuungskraft', 'kunde') THEN
        RETURN NEW;
    END IF;
    PERFORM 1 FROM roles r WHERE r.tenant_id = NEW.tenant_id AND r.key = NEW.role_key FOR KEY SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'unknown role %', NEW.role_key USING ERRCODE = 'foreign_key_violation';
    END IF;
    RETURN NEW;
END;
$$;
