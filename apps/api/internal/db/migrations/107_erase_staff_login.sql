-- A staff login without an employee record is erased on its own: erase_logins
-- reaches the logins of a client or employee only. Like it, this is the one way
-- the application role may rename a login.
CREATE OR REPLACE FUNCTION erase_staff_login(p_user_id UUID)
RETURNS VOID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'erase_staff_login needs a tenant context';
    END IF;
    PERFORM 1 FROM users WHERE tenant_id = v_tenant AND id = p_user_id
        AND client_id IS NULL AND employee_id IS NULL AND NOT active;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'only a blocked staff login without a record can be erased' USING ERRCODE = '42501';
    END IF;
    DELETE FROM api_keys WHERE tenant_id = v_tenant AND user_id = p_user_id;
    DELETE FROM password_tokens WHERE tenant_id = v_tenant AND user_id = p_user_id;
    UPDATE users SET password_hash = NULL, name = 'Gelöscht', email = 'geloescht-' || id::text || '@invalid'
    WHERE tenant_id = v_tenant AND id = p_user_id;
END;
$$;
REVOKE ALL ON FUNCTION erase_staff_login(UUID) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION erase_staff_login(UUID) TO matthias_app;
