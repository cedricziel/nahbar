-- The settings screen edits the per-level dunning fees. The app role may change
-- only those columns of its tenant row; every other tenant column stays read-only.
GRANT UPDATE (dunning_fee1_cents, dunning_fee2_cents, dunning_fee3_cents) ON tenants TO matthias_app;
