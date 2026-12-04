-- The last working day of an employee who leaves (Austrittsdatum). Target
-- hours end with it, and no assignment may run past it. NULL means no exit
-- is planned.
ALTER TABLE employees ADD COLUMN IF NOT EXISTS exit_date DATE;
ALTER TABLE employees DROP CONSTRAINT IF EXISTS employees_exit_after_start;
ALTER TABLE employees ADD CONSTRAINT employees_exit_after_start CHECK (exit_date IS NULL OR exit_date >= start_date);
