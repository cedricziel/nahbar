-- How long a tenant keeps chat messages, in months (openspec change "chat").
-- NULL, the default, keeps them indefinitely.
ALTER TABLE tenants ADD COLUMN IF NOT EXISTS chat_retention_months INTEGER
    CHECK (chat_retention_months BETWEEN 1 AND 360);
GRANT UPDATE (chat_retention_months) ON tenants TO matthias_app;
