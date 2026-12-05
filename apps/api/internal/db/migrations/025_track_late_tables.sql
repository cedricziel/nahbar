-- Tables that 022 and 023 created after the change history was designed.
--
-- Webhook subscriptions: the signing secret never enters the history; the
-- failure counter and updated_at change with every delivery and would fill it
-- with noise. Deliveries are a technical log and stay exempt.
SELECT track_entity('webhook_subscriptions', 'webhook_subscription', 'secret,consecutive_failures,updated_at');

-- Budget rates: the amounts a tenant sets are business data worth a history.
SELECT track_entity('budget_rates', 'budget_rate');
