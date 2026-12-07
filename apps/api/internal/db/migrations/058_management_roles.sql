-- An existing custom key must never acquire system grants on upgrade.
ALTER TABLE roles ADD CONSTRAINT roles_management_keys_reserved
    CHECK (key NOT IN ('verwaltung', 'geschaeftsfuehrung'));

CREATE OR REPLACE FUNCTION user_roles_check_key()
RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    IF NEW.role_key IN ('buero', 'pdl', 'teamleitung', 'betreuungskraft', 'kunde', 'verwaltung', 'geschaeftsfuehrung') THEN
        RETURN NEW;
    END IF;
    PERFORM 1 FROM roles r WHERE r.tenant_id = NEW.tenant_id AND r.key = NEW.role_key FOR KEY SHARE;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'unknown role %', NEW.role_key USING ERRCODE = 'foreign_key_violation';
    END IF;
    RETURN NEW;
END;
$$;
