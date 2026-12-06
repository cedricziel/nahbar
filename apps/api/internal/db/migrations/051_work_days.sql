-- Work days of the carers (openspec change "arbeitszeit"): the working time
-- runs from the start at home or in the office until the carer ends the day,
-- over all visits and the drives between them. A work day holds times and the
-- choice home or office, no position. It is payroll data and follows the
-- employee's billing retention; the table is tracked by track_entity.
CREATE TABLE IF NOT EXISTS work_days (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id UUID NOT NULL,
    started_at  TIMESTAMPTZ NOT NULL,
    ended_at    TIMESTAMPTZ,
    start_place TEXT NOT NULL CHECK (start_place IN ('home', 'office')),
    -- The carer entered the start afterwards instead of tapping it.
    backfilled  BOOLEAN NOT NULL DEFAULT false,
    -- A team lead or the office corrected the times or the start place; the
    -- reason is the one of the last correction, the audit log holds them all.
    corrected   BOOLEAN NOT NULL DEFAULT false,
    correction_reason TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT work_days_range CHECK (ended_at IS NULL OR ended_at >= started_at),
    CONSTRAINT work_days_employee_fk FOREIGN KEY (tenant_id, employee_id)
        REFERENCES employees (tenant_id, id) ON DELETE CASCADE
);
-- At most one open work day per employee.
CREATE UNIQUE INDEX IF NOT EXISTS work_days_one_open ON work_days (tenant_id, employee_id) WHERE ended_at IS NULL;
CREATE INDEX IF NOT EXISTS work_days_employee_idx ON work_days (tenant_id, employee_id, started_at);
CREATE INDEX IF NOT EXISTS work_days_started_idx ON work_days (tenant_id, started_at);

GRANT SELECT, INSERT, UPDATE ON work_days TO matthias_app;

ALTER TABLE work_days ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_days FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON work_days;
CREATE POLICY tenant_isolation ON work_days
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

SELECT track_entity('work_days', 'work_day', '');
