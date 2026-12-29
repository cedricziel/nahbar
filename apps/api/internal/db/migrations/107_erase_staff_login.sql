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

-- People often name a device after themselves. The names of an erased login's
-- devices go from the devices and from their history, which the application
-- role cannot touch otherwise.
CREATE OR REPLACE FUNCTION forget_device_names(p_users UUID[])
RETURNS VOID
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'forget_device_names needs a tenant context' USING ERRCODE = '42501';
    END IF;
    PERFORM assert_history_erasable(v_tenant, 'user', p_users);
    UPDATE user_devices SET name = '' WHERE tenant_id = v_tenant AND user_id = ANY (p_users) AND name <> '';
    -- After the update, so that the entry it wrote is covered.
    UPDATE entity_changes
    SET before = null_state_fields(before, '{name}'), after = null_state_fields(after, '{name}')
    WHERE tenant_id = v_tenant AND entity = 'user_devices'
      AND entity_id IN (SELECT id FROM user_devices WHERE tenant_id = v_tenant AND user_id = ANY (p_users))
      AND (before ? 'name' OR after ? 'name');
END;
$$;
REVOKE ALL ON FUNCTION forget_device_names(UUID[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION forget_device_names(UUID[]) TO matthias_app;
