-- Matthias / Nahbar – initial schema
-- All business tables carry tenant_id. Row-Level-Security is enforced for the
-- non-owner application role; migrations and seed run as the database owner.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS tenants (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name          TEXT NOT NULL,
    slug          TEXT NOT NULL UNIQUE,
    street        TEXT NOT NULL DEFAULT '',
    zip           TEXT NOT NULL DEFAULT '',
    city          TEXT NOT NULL DEFAULT '',
    phone         TEXT NOT NULL DEFAULT '',
    email         TEXT NOT NULL DEFAULT '',
    tax_id        TEXT NOT NULL DEFAULT '',
    ik_number     TEXT NOT NULL DEFAULT '',
    logo_url      TEXT NOT NULL DEFAULT '',
    office_address TEXT NOT NULL DEFAULT '',
    office_lat    DOUBLE PRECISION NOT NULL DEFAULT 51.2277,
    office_lng    DOUBLE PRECISION NOT NULL DEFAULT 6.7735,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    email         TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    name          TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('office','pdl','teamlead','field','client')),
    employee_id   UUID,
    client_id     UUID,
    team          TEXT NOT NULL DEFAULT '',
    active        BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, email)
);
CREATE INDEX IF NOT EXISTS users_email_idx ON users (lower(email));

CREATE TABLE IF NOT EXISTS payers (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    type       TEXT NOT NULL CHECK (type IN ('pflegekasse','private_insurance','social_welfare','municipality','self_payer','other')),
    ik_number  TEXT NOT NULL DEFAULT '',
    email      TEXT NOT NULL DEFAULT '',
    phone      TEXT NOT NULL DEFAULT '',
    street     TEXT NOT NULL DEFAULT '',
    zip        TEXT NOT NULL DEFAULT '',
    city       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS service_types (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    code        TEXT NOT NULL,
    name        TEXT NOT NULL,
    category    TEXT NOT NULL CHECK (category IN ('einzelbetreuung','gruppenbetreuung','hauswirtschaft','begleitung','entlastung','individuelle_hilfe','verhinderungspflege')),
    price_cents INTEGER NOT NULL CHECK (price_cents >= 0),
    unit        TEXT NOT NULL DEFAULT 'hour',
    active      BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, code)
);

CREATE TABLE IF NOT EXISTS employees (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id          UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    first_name         TEXT NOT NULL,
    last_name          TEXT NOT NULL,
    email              TEXT NOT NULL DEFAULT '',
    phone              TEXT NOT NULL DEFAULT '',
    employment_type    TEXT NOT NULL CHECK (employment_type IN ('full_time','part_time','minijob','honorary')),
    weekly_hours       NUMERIC(5,2) NOT NULL DEFAULT 0,
    vacation_days      NUMERIC(4,1) NOT NULL DEFAULT 30,
    vacation_carryover NUMERIC(4,1) NOT NULL DEFAULT 0,
    qualifications     JSONB NOT NULL DEFAULT '[]'::jsonb,
    team               TEXT NOT NULL DEFAULT '',
    location           TEXT NOT NULL DEFAULT '',
    home_address       TEXT NOT NULL DEFAULT '',
    home_lat           DOUBLE PRECISION NOT NULL DEFAULT 51.2277,
    home_lng           DOUBLE PRECISION NOT NULL DEFAULT 6.7735,
    start_date         DATE NOT NULL DEFAULT CURRENT_DATE,
    active             BOOLEAN NOT NULL DEFAULT true,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS clients (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id                UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    first_name               TEXT NOT NULL,
    last_name                TEXT NOT NULL,
    birth_date               DATE NOT NULL,
    care_level               INTEGER NOT NULL DEFAULT 0 CHECK (care_level BETWEEN 0 AND 5),
    street                   TEXT NOT NULL DEFAULT '',
    zip                      TEXT NOT NULL DEFAULT '',
    city                     TEXT NOT NULL DEFAULT '',
    lat                      DOUBLE PRECISION NOT NULL DEFAULT 51.2277,
    lng                      DOUBLE PRECISION NOT NULL DEFAULT 6.7735,
    phone                    TEXT NOT NULL DEFAULT '',
    email                    TEXT NOT NULL DEFAULT '',
    payer_id                 UUID REFERENCES payers(id) ON DELETE SET NULL,
    billing_mode             TEXT NOT NULL DEFAULT 'assignment' CHECK (billing_mode IN ('assignment','private')),
    assignment_signed        BOOLEAN NOT NULL DEFAULT true,
    budget_cents             INTEGER NOT NULL DEFAULT 13100,
    verhinderung_budget_cents INTEGER NOT NULL DEFAULT 161200,
    status                   TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active','paused','ended')),
    start_date               DATE NOT NULL DEFAULT CURRENT_DATE,
    end_date                 DATE,
    notes                    TEXT NOT NULL DEFAULT '',
    contacts                 JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE users ADD CONSTRAINT users_employee_fk FOREIGN KEY (employee_id) REFERENCES employees(id) ON DELETE SET NULL;
ALTER TABLE users ADD CONSTRAINT users_client_fk FOREIGN KEY (client_id) REFERENCES clients(id) ON DELETE SET NULL;

CREATE TABLE IF NOT EXISTS assignments (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    client_id       UUID NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    employee_id     UUID NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    service_type_id UUID NOT NULL REFERENCES service_types(id),
    weekday         INTEGER NOT NULL CHECK (weekday BETWEEN 1 AND 7),
    start_time      TIME NOT NULL,
    end_time        TIME NOT NULL,
    valid_from      DATE NOT NULL,
    valid_to        DATE,
    active          BOOLEAN NOT NULL DEFAULT true,
    notes           TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (end_time > start_time)
);

CREATE TABLE IF NOT EXISTS visits (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    assignment_id   UUID REFERENCES assignments(id) ON DELETE SET NULL,
    client_id       UUID NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    employee_id     UUID NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    service_type_id UUID NOT NULL REFERENCES service_types(id),
    planned_start   TIMESTAMPTZ NOT NULL,
    planned_end     TIMESTAMPTZ NOT NULL,
    actual_start    TIMESTAMPTZ,
    actual_end      TIMESTAMPTZ,
    start_lat       DOUBLE PRECISION,
    start_lng       DOUBLE PRECISION,
    start_accuracy  DOUBLE PRECISION,
    end_lat         DOUBLE PRECISION,
    end_lng         DOUBLE PRECISION,
    end_accuracy    DOUBLE PRECISION,
    status          TEXT NOT NULL DEFAULT 'planned' CHECK (status IN ('planned','in_progress','completed','missed','cancelled')),
    price_cents     INTEGER NOT NULL DEFAULT 0,
    notes           TEXT NOT NULL DEFAULT '',
    signature_data  TEXT NOT NULL DEFAULT '',
    photo_urls      JSONB NOT NULL DEFAULT '[]'::jsonb,
    voice_note_url  TEXT NOT NULL DEFAULT '',
    invoice_id      UUID,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS visits_employee_start_idx ON visits (tenant_id, employee_id, planned_start);
CREATE INDEX IF NOT EXISTS visits_client_start_idx ON visits (tenant_id, client_id, planned_start);
CREATE INDEX IF NOT EXISTS visits_status_idx ON visits (tenant_id, status);

CREATE TABLE IF NOT EXISTS absences (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id UUID NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    type        TEXT NOT NULL CHECK (type IN ('vacation','sick','other')),
    start_date  DATE NOT NULL,
    end_date    DATE NOT NULL,
    days        NUMERIC(4,1) NOT NULL DEFAULT 0,
    status      TEXT NOT NULL DEFAULT 'requested' CHECK (status IN ('requested','approved','rejected')),
    note        TEXT NOT NULL DEFAULT '',
    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at  TIMESTAMPTZ,
    decided_by  UUID REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS absences_employee_idx ON absences (tenant_id, employee_id, start_date);

CREATE TABLE IF NOT EXISTS invoices (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    number        TEXT,
    client_id     UUID NOT NULL REFERENCES clients(id),
    payer_id      UUID REFERENCES payers(id),
    period_start  DATE NOT NULL,
    period_end    DATE NOT NULL,
    status        TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','issued','paid','cancelled')),
    subtotal_cents INTEGER NOT NULL DEFAULT 0,
    total_cents   INTEGER NOT NULL DEFAULT 0,
    issued_at     TIMESTAMPTZ,
    due_date      DATE,
    paid_at       TIMESTAMPTZ,
    notes         TEXT NOT NULL DEFAULT '',
    pdf_path      TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, number)
);

ALTER TABLE visits ADD CONSTRAINT visits_invoice_fk FOREIGN KEY (invoice_id) REFERENCES invoices(id) ON DELETE SET NULL;

CREATE TABLE IF NOT EXISTS invoice_lines (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    invoice_id       UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    service_type_id  UUID REFERENCES service_types(id),
    description      TEXT NOT NULL,
    quantity_minutes INTEGER NOT NULL DEFAULT 0,
    unit_price_cents INTEGER NOT NULL DEFAULT 0,
    amount_cents     INTEGER NOT NULL DEFAULT 0,
    line_no          INTEGER NOT NULL DEFAULT 1
);
CREATE INDEX IF NOT EXISTS invoice_lines_invoice_idx ON invoice_lines (invoice_id);

CREATE TABLE IF NOT EXISTS trips (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id    UUID NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    visit_id       UUID REFERENCES visits(id) ON DELETE SET NULL,
    trip_date      DATE NOT NULL,
    from_label     TEXT NOT NULL DEFAULT '',
    from_lat       DOUBLE PRECISION,
    from_lng       DOUBLE PRECISION,
    to_label       TEXT NOT NULL DEFAULT '',
    to_lat         DOUBLE PRECISION,
    to_lng         DOUBLE PRECISION,
    distance_km    NUMERIC(6,1) NOT NULL DEFAULT 0,
    distance_source TEXT NOT NULL DEFAULT 'routing' CHECK (distance_source IN ('routing','haversine','manual')),
    rate_cents     INTEGER NOT NULL DEFAULT 30,
    amount_cents   INTEGER NOT NULL DEFAULT 0,
    status         TEXT NOT NULL DEFAULT 'complete' CHECK (status IN ('planned','complete','incomplete')),
    statement_id   UUID,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS trips_employee_date_idx ON trips (tenant_id, employee_id, trip_date);

CREATE TABLE IF NOT EXISTS travel_statements (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    employee_id   UUID NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    period_start  DATE NOT NULL,
    period_end    DATE NOT NULL,
    total_km      NUMERIC(8,1) NOT NULL DEFAULT 0,
    total_cents   INTEGER NOT NULL DEFAULT 0,
    status        TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','submitted','approved','rejected')),
    submitted_at  TIMESTAMPTZ,
    approved_at   TIMESTAMPTZ,
    approved_by   UUID REFERENCES users(id) ON DELETE SET NULL,
    note          TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE trips ADD CONSTRAINT trips_statement_fk FOREIGN KEY (statement_id) REFERENCES travel_statements(id) ON DELETE SET NULL;

CREATE TABLE IF NOT EXISTS audit_log (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    action     TEXT NOT NULL,
    entity     TEXT NOT NULL,
    entity_id  UUID,
    before     JSONB,
    after      JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS audit_tenant_created_idx ON audit_log (tenant_id, created_at DESC);

-- Application role: the API connects as this non-owner role so RLS applies.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'matthias_app') THEN
        CREATE ROLE matthias_app LOGIN PASSWORD 'matthias_app_dev';
    END IF;
END
$$;

GRANT USAGE ON SCHEMA public TO matthias_app;
GRANT SELECT ON tenants, users TO matthias_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON
    payers, service_types, employees, clients, assignments, visits,
    absences, invoices, invoice_lines, trips, travel_statements, audit_log
TO matthias_app;

-- RLS for business data. users/tenants stay readable for login; all access is
-- additionally filtered by tenant_id in the application queries.
DO $$
DECLARE t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY['payers','service_types','employees','clients','assignments','visits','absences','invoices','invoice_lines','trips','travel_statements','audit_log']
    LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', t);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (tenant_id = nullif(current_setting(''app.tenant_id'', true), '''')::uuid) WITH CHECK (tenant_id = nullif(current_setting(''app.tenant_id'', true), '''')::uuid)',
            t
        );
    END LOOP;
END
$$;
