-- Webhook subscriptions of a tenant and the log of their deliveries. A delivery
-- stores no payload: it is rebuilt from its source on every attempt, so the log
-- holds only what is needed to show and retry it.

CREATE TABLE IF NOT EXISTS webhook_subscriptions (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id            UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    url                  TEXT NOT NULL CHECK (char_length(url) <= 2048),
    event_types          TEXT[] NOT NULL CHECK (cardinality(event_types) > 0),
    active               BOOLEAN NOT NULL DEFAULT true,
    -- Plain text because the server signs with it; RLS keeps it within the tenant.
    secret               TEXT NOT NULL,
    -- Deliveries given up on in a row; the subscription pauses at 50.
    consecutive_failures INTEGER NOT NULL DEFAULT 0 CHECK (consecutive_failures >= 0),
    created_by           UUID,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT webhook_subscriptions_tenant_id_id_key UNIQUE (tenant_id, id),
    CONSTRAINT webhook_subscriptions_created_by_fk FOREIGN KEY (tenant_id, created_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (created_by)
);

CREATE INDEX IF NOT EXISTS webhook_subscriptions_tenant_idx ON webhook_subscriptions (tenant_id, created_at);

CREATE TABLE IF NOT EXISTS webhook_deliveries (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    subscription_id  UUID NOT NULL,
    -- Where the event comes from ('test' for test events) and its row there;
    -- source_id is NULL for test events.
    source           TEXT NOT NULL,
    source_id        UUID,
    event_type       TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'succeeded', 'failed')),
    attempts         INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    next_attempt_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_attempt_at  TIMESTAMPTZ,
    last_status_code INTEGER,
    -- The start of the receiver's answer, cut to 2 KB by the worker.
    last_response    TEXT,
    last_error       TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT webhook_deliveries_subscription_fk FOREIGN KEY (tenant_id, subscription_id)
        REFERENCES webhook_subscriptions (tenant_id, id) ON DELETE CASCADE,
    -- A repeated run of the dispatcher must not queue an event twice.
    CONSTRAINT webhook_deliveries_source_key UNIQUE (source, source_id, subscription_id)
);

CREATE INDEX IF NOT EXISTS webhook_deliveries_due_idx ON webhook_deliveries (next_attempt_at) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS webhook_deliveries_subscription_idx ON webhook_deliveries (tenant_id, subscription_id, created_at DESC);
CREATE INDEX IF NOT EXISTS webhook_deliveries_updated_idx ON webhook_deliveries (updated_at);

GRANT SELECT, INSERT, UPDATE, DELETE ON webhook_subscriptions, webhook_deliveries TO matthias_app;

ALTER TABLE webhook_subscriptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE webhook_subscriptions FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON webhook_subscriptions;
CREATE POLICY tenant_isolation ON webhook_subscriptions
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

ALTER TABLE webhook_deliveries ENABLE ROW LEVEL SECURITY;
ALTER TABLE webhook_deliveries FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON webhook_deliveries;
CREATE POLICY tenant_isolation ON webhook_deliveries
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- The worker has no tenant context until it knows whose deliveries are due, so
-- it asks this narrow SECURITY DEFINER function, which exposes tenant ids only.
CREATE OR REPLACE FUNCTION webhook_tenants_with_due_deliveries()
RETURNS SETOF UUID
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT DISTINCT tenant_id FROM webhook_deliveries WHERE status = 'pending' AND next_attempt_at <= now();
$$;
REVOKE ALL ON FUNCTION webhook_tenants_with_due_deliveries() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION webhook_tenants_with_due_deliveries() TO matthias_app;
