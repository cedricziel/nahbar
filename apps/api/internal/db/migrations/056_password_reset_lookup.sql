CREATE FUNCTION password_reset_phone(p_phone TEXT)
RETURNS TEXT
LANGUAGE sql
IMMUTABLE
STRICT
SET search_path = public, pg_temp
AS $$
    SELECT CASE
        WHEN digits ~ '^[+][1-9][0-9]{6,14}$' THEN digits
        WHEN digits ~ '^00[1-9][0-9]{6,14}$' THEN '+' || substr(digits, 3)
        WHEN digits ~ '^0[1-9][0-9]{5,12}$' THEN '+49' || substr(digits, 2)
        ELSE NULL
    END
    -- Unicode White_Space, matching Go's unicode.IsSpace, plus phone punctuation.
    FROM (SELECT translate(p_phone, U&' ()-./\0009\000A\000B\000C\000D\0085\00A0\1680\2000\2001\2002\2003\2004\2005\2006\2007\2008\2009\200A\2028\2029\202F\205F\3000', '') AS digits) AS phone;
$$;
REVOKE ALL ON FUNCTION password_reset_phone(TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION password_reset_phone(TEXT) TO matthias_app;

CREATE INDEX employees_password_reset_phone_idx ON employees (password_reset_phone(phone))
    WHERE password_reset_phone(phone) IS NOT NULL;

-- Resolve only the IDs needed to open a tenant transaction. Shared phone
-- numbers are ambiguous even if one of the logins is blocked.
CREATE FUNCTION lookup_password_reset(p_email TEXT, p_phone TEXT)
RETURNS TABLE (user_id UUID, tenant_id UUID)
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    WITH matches AS (
        SELECT u.id, u.tenant_id
        FROM users u
        WHERE p_email <> '' AND p_phone = '' AND lower(u.email) = p_email
        UNION ALL
        SELECT u.id, u.tenant_id
        FROM employees e JOIN users u ON u.employee_id = e.id AND u.tenant_id = e.tenant_id
        WHERE p_email = '' AND p_phone <> '' AND password_reset_phone(e.phone) = p_phone
    )
    SELECT m.id, m.tenant_id
    FROM matches m
    WHERE (SELECT count(*) FROM matches) = 1 AND user_can_sign_in(m.id);
$$;
REVOKE ALL ON FUNCTION lookup_password_reset(TEXT, TEXT) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lookup_password_reset(TEXT, TEXT) TO matthias_app;
