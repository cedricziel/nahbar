-- Full time at 39.5 hours and the police certificate as a file (openspec change
-- "vollzeit-und-fuehrungszeugnis").

-- 1. Full-time weekly hours. 40 was only the default of 071; a tenant still on
-- it moves to 39.5, and its part-time staff who work 39.5 hours or more become
-- full time. Honorary and minijob staff keep their type: the boxes take
-- precedence over the hours. Every moved tenant gets an audit entry without a user.
ALTER TABLE tenants ALTER COLUMN full_time_weekly_hours SET DEFAULT 39.5;

WITH moved AS (
    UPDATE tenants SET full_time_weekly_hours = 39.5 WHERE full_time_weekly_hours = 40 RETURNING id
), logged AS (
    INSERT INTO audit_log (tenant_id, action, entity, entity_id, before, after)
    SELECT id, 'update', 'full_time_hours', id,
           '{"fullTimeWeeklyHours": 40}'::jsonb, '{"fullTimeWeeklyHours": 39.5}'::jsonb
    FROM moved
)
UPDATE employees SET employment_type = 'full_time'
WHERE tenant_id IN (SELECT id FROM moved) AND employment_type = 'part_time' AND weekly_hours >= 39.5;

-- 2. Police certificate as a file. A document without a file stays readable as
-- "seen only" where the earlier rule allowed it, but the application can no
-- longer write one: it has no right on seen_only, and the table demands a file
-- unless that flag is set.
ALTER TABLE employee_documents ADD COLUMN seen_only BOOLEAN NOT NULL DEFAULT false;
UPDATE employee_documents SET seen_only = true WHERE data IS NULL;

ALTER TABLE employee_documents DROP CONSTRAINT employee_documents_file_required;
ALTER TABLE employee_documents ADD CONSTRAINT employee_documents_file_required CHECK (data IS NOT NULL OR seen_only);

REVOKE INSERT ON employee_documents FROM matthias_app;
GRANT INSERT (id, tenant_id, employee_id, kind, checked_on, valid_until, content_type, filename, size_bytes, data, note,
              created_by, created_at) ON employee_documents TO matthias_app;
