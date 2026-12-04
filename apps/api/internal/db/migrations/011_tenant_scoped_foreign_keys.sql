-- Foreign keys are checked without row-level security, so a single-column key
-- lets a row point at another tenant's row. Every reference between tenant
-- tables becomes a composite key on (tenant_id, x_id) -> (tenant_id, id), which
-- the database can only satisfy within one tenant.
--
-- The migration refuses to run while an existing row already crosses tenants;
-- the error lists each offending reference so the data can be repaired first.

ALTER TABLE users             ADD CONSTRAINT users_tenant_id_id_key             UNIQUE (tenant_id, id);
ALTER TABLE payers            ADD CONSTRAINT payers_tenant_id_id_key            UNIQUE (tenant_id, id);
ALTER TABLE service_types     ADD CONSTRAINT service_types_tenant_id_id_key     UNIQUE (tenant_id, id);
ALTER TABLE employees         ADD CONSTRAINT employees_tenant_id_id_key         UNIQUE (tenant_id, id);
ALTER TABLE clients           ADD CONSTRAINT clients_tenant_id_id_key           UNIQUE (tenant_id, id);
ALTER TABLE assignments       ADD CONSTRAINT assignments_tenant_id_id_key       UNIQUE (tenant_id, id);
ALTER TABLE visits            ADD CONSTRAINT visits_tenant_id_id_key            UNIQUE (tenant_id, id);
ALTER TABLE invoices          ADD CONSTRAINT invoices_tenant_id_id_key          UNIQUE (tenant_id, id);
ALTER TABLE travel_statements ADD CONSTRAINT travel_statements_tenant_id_id_key UNIQUE (tenant_id, id);

DO $$
DECLARE
    -- child table, column, parent table, ON DELETE action
    refs CONSTANT TEXT[][] := ARRAY[
        ['users',                     'employee_id',          'employees',         'SET NULL'],
        ['users',                     'client_id',            'clients',           'SET NULL'],
        ['clients',                   'payer_id',             'payers',            'SET NULL'],
        ['assignments',               'client_id',            'clients',           'CASCADE'],
        ['assignments',               'employee_id',          'employees',         'CASCADE'],
        ['assignments',               'service_type_id',      'service_types',     'NO ACTION'],
        ['visits',                    'assignment_id',        'assignments',       'SET NULL'],
        ['visits',                    'client_id',            'clients',           'CASCADE'],
        ['visits',                    'employee_id',          'employees',         'CASCADE'],
        ['visits',                    'original_employee_id', 'employees',         'SET NULL'],
        ['visits',                    'service_type_id',      'service_types',     'NO ACTION'],
        ['visits',                    'invoice_id',           'invoices',          'SET NULL'],
        ['absences',                  'employee_id',          'employees',         'CASCADE'],
        ['absences',                  'decided_by',           'users',             'SET NULL'],
        ['invoices',                  'client_id',            'clients',           'NO ACTION'],
        ['invoices',                  'payer_id',             'payers',            'NO ACTION'],
        ['invoice_lines',             'invoice_id',           'invoices',          'CASCADE'],
        ['invoice_lines',             'service_type_id',      'service_types',     'NO ACTION'],
        ['trips',                     'employee_id',          'employees',         'CASCADE'],
        ['trips',                     'visit_id',             'visits',            'SET NULL'],
        ['trips',                     'statement_id',         'travel_statements', 'SET NULL'],
        ['travel_statements',         'employee_id',          'employees',         'CASCADE'],
        ['travel_statements',         'approved_by',          'users',             'SET NULL'],
        ['audit_log',                 'user_id',              'users',             'SET NULL'],
        ['api_keys',                  'user_id',              'users',             'CASCADE'],
        ['dunning_entries',           'invoice_id',           'invoices',          'CASCADE'],
        ['dunning_entries',           'created_by',           'users',             'SET NULL'],
        ['service_price_versions',    'service_type_id',      'service_types',     'CASCADE'],
        ['assistant_pending_actions', 'user_id',              'users',             'CASCADE'],
        ['idempotency_keys',          'user_id',              'users',             'CASCADE'],
        ['mileage_rates',             'created_by',           'users',             'SET NULL'],
        ['visit_attachments',         'visit_id',             'visits',            'CASCADE'],
        ['visit_attachments',         'created_by',           'users',             'SET NULL']
    ];
    child TEXT; col TEXT; parent TEXT; action TEXT;
    old_fk TEXT;
    n BIGINT;
    violations TEXT := '';
BEGIN
    FOR i IN 1 .. array_length(refs, 1) LOOP
        child := refs[i][1]; col := refs[i][2]; parent := refs[i][3];
        EXECUTE format(
            'SELECT count(*) FROM %I c JOIN %I p ON p.id = c.%I WHERE p.tenant_id <> c.tenant_id',
            child, parent, col) INTO n;
        IF n > 0 THEN
            violations := violations || format(E'\n  %s.%s -> %s: %s row(s)', child, col, parent, n);
        END IF;
    END LOOP;
    IF violations <> '' THEN
        RAISE EXCEPTION 'rows reference another tenant; repair them before migrating:%', violations;
    END IF;

    FOR i IN 1 .. array_length(refs, 1) LOOP
        child := refs[i][1]; col := refs[i][2]; parent := refs[i][3]; action := refs[i][4];
        SELECT c.conname INTO STRICT old_fk
        FROM pg_constraint c
        WHERE c.contype = 'f'
          AND c.conrelid = child::regclass
          AND c.confrelid = parent::regclass
          AND c.conkey = ARRAY[(SELECT attnum FROM pg_attribute WHERE attrelid = child::regclass AND attname = col)];
        EXECUTE format('ALTER TABLE %I DROP CONSTRAINT %I', child, old_fk);
        -- SET NULL must clear only the reference: tenant_id is NOT NULL.
        IF action = 'SET NULL' THEN
            action := format('SET NULL (%I)', col);
        END IF;
        EXECUTE format(
            'ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (tenant_id, %I) REFERENCES %I (tenant_id, id) ON DELETE %s',
            child, child || '_' || col || '_tenant_fkey', col, parent, action);
    END LOOP;
END
$$;
