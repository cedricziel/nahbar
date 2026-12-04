-- Indexes for the list, schedule, utilization and dashboard queries (task 7.3),
-- found with EXPLAIN ANALYZE on a tenant of ~80k visits. Tenant-scoped lookups
-- lead with tenant_id; foreign keys without a supporting index are covered so
-- cascading deletes and SET NULL do not scan the referencing table.

-- Visits are filtered by date range across the tenant (schedule, dashboard,
-- visit lists) and joined back from assignments and invoices.
CREATE INDEX IF NOT EXISTS visits_tenant_start_idx ON visits (tenant_id, planned_start);
CREATE INDEX IF NOT EXISTS visits_assignment_idx ON visits (assignment_id) WHERE assignment_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS visits_invoice_idx ON visits (invoice_id) WHERE invoice_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS visits_service_type_idx ON visits (service_type_id);

-- Trips are listed per month and per statement.
CREATE INDEX IF NOT EXISTS trips_tenant_date_idx ON trips (tenant_id, trip_date);
CREATE INDEX IF NOT EXISTS trips_statement_idx ON trips (statement_id) WHERE statement_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS trips_visit_idx ON trips (visit_id) WHERE visit_id IS NOT NULL;

-- Invoices are filtered by status and per client.
CREATE INDEX IF NOT EXISTS invoices_tenant_status_idx ON invoices (tenant_id, status);
CREATE INDEX IF NOT EXISTS invoices_client_idx ON invoices (client_id);

-- Pending absence requests are counted on the dashboard.
CREATE INDEX IF NOT EXISTS absences_tenant_status_idx ON absences (tenant_id, status);

-- Master data lists and the references that point at them.
CREATE INDEX IF NOT EXISTS clients_tenant_name_idx ON clients (tenant_id, last_name, first_name);
CREATE INDEX IF NOT EXISTS clients_payer_idx ON clients (payer_id) WHERE payer_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS employees_tenant_name_idx ON employees (tenant_id, last_name, first_name);
CREATE INDEX IF NOT EXISTS assignments_employee_idx ON assignments (employee_id);
CREATE INDEX IF NOT EXISTS assignments_client_idx ON assignments (client_id);
CREATE INDEX IF NOT EXISTS travel_statements_employee_idx ON travel_statements (employee_id);
