-- Fan-out of committed changes to webhook deliveries (openspec change
-- "ereignisse-und-webhooks"). The change log is the outbox: a dispatcher reads
-- entity_changes and audit_log, only rows of finished transactions, and queues a
-- delivery per matching subscription.

-- Everything below next_tx is dispatched. seq does not follow commit order, so
-- the dispatcher walks transaction ids instead: a row is read once every
-- transaction below its own id has ended. The first value is the current xmin,
-- so changes made before this migration are never sent.
CREATE TABLE IF NOT EXISTS webhook_dispatch_cursor (
    singleton BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
    next_tx   xid8 NOT NULL
);
INSERT INTO webhook_dispatch_cursor (singleton, next_tx)
VALUES (true, pg_snapshot_xmin(pg_current_snapshot()))
ON CONFLICT (singleton) DO NOTHING;
GRANT SELECT, UPDATE ON webhook_dispatch_cursor TO matthias_app;

-- entity_changes has no row id, but seq is unique across it and audit_log, so
-- seq names the source row of a delivery. A repeated dispatcher run cannot queue
-- an event twice.
ALTER TABLE webhook_deliveries DROP CONSTRAINT IF EXISTS webhook_deliveries_source_key;
ALTER TABLE webhook_deliveries DROP COLUMN IF EXISTS source_id;
ALTER TABLE webhook_deliveries ADD COLUMN IF NOT EXISTS source_seq BIGINT;
CREATE UNIQUE INDEX IF NOT EXISTS webhook_deliveries_source_seq_key
    ON webhook_deliveries (source, source_seq, subscription_id) WHERE source_seq IS NOT NULL;

-- A subscription only receives events that happened while it was active: the
-- start of its latest active period. Dispatching can run after a resume, so the
-- flag alone would let an event of the pause through.
ALTER TABLE webhook_subscriptions ADD COLUMN IF NOT EXISTS active_since TIMESTAMPTZ NOT NULL DEFAULT now();

-- The dispatcher has no tenant context until it knows whose changes are in its
-- window, so it asks this narrow SECURITY DEFINER function, which exposes tenant
-- ids only: tenants that use the webhooks module, have an active subscription
-- and changed something in the window.
CREATE OR REPLACE FUNCTION webhook_tenants_with_changes(p_from xid8, p_to xid8)
RETURNS SETOF UUID
LANGUAGE sql
STABLE
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
    SELECT DISTINCT s.tenant_id
    FROM webhook_subscriptions s
    JOIN tenants t ON t.id = s.tenant_id
    WHERE s.active AND NOT 'webhooks' = ANY(t.disabled_modules)
      AND (EXISTS (SELECT 1 FROM entity_changes c
                   WHERE c.tenant_id = s.tenant_id AND c.tx_id >= p_from AND c.tx_id < p_to)
        OR EXISTS (SELECT 1 FROM audit_log a
                   WHERE a.tenant_id = s.tenant_id AND a.tx_id >= p_from AND a.tx_id < p_to));
$$;
REVOKE ALL ON FUNCTION webhook_tenants_with_changes(xid8, xid8) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION webhook_tenants_with_changes(xid8, xid8) TO matthias_app;
