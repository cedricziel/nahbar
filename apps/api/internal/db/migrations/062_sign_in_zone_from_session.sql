-- The exit date ends at midnight of the service zone, which is the TZ of the
-- service and the TimeZone of every pooled session (db.Open). 014 fixed the
-- zone to Europe/Berlin, so a service running in another zone judged the day
-- wrong for the hours in between and locked out an employee on their last day.
CREATE OR REPLACE FUNCTION user_can_sign_in(p_user_id UUID)
RETURNS BOOLEAN
LANGUAGE sql
STABLE
SET search_path = public
AS $$
    SELECT EXISTS (
        SELECT 1 FROM users u
        LEFT JOIN employees e ON e.id = u.employee_id
        WHERE u.id = p_user_id AND u.active
          AND (e.exit_date IS NULL OR e.exit_date >= current_date)
    );
$$;
