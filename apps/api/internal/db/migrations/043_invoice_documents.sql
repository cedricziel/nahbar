-- The PDFs of issued invoices and credit notes and their Leistungsnachweis,
-- frozen at issue time (GoBD): a reprint returns these bytes, not a fresh
-- rendering from master data that may have changed since. Stored in Postgres
-- like client documents. backfilled marks documents rendered after the fact
-- for invoices issued before this table existed.
CREATE TABLE IF NOT EXISTS invoice_documents (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    invoice_id   UUID NOT NULL,
    kind         TEXT NOT NULL CHECK (kind IN ('invoice', 'proof')),
    filename     TEXT NOT NULL,
    size_bytes   INTEGER NOT NULL,
    sha256       TEXT NOT NULL,
    data         BYTEA NOT NULL CHECK (length(data) > 0),
    backfilled   BOOLEAN NOT NULL DEFAULT false,
    retain_until DATE NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT invoice_documents_invoice_fk FOREIGN KEY (tenant_id, invoice_id)
        REFERENCES invoices (tenant_id, id) ON DELETE CASCADE,
    UNIQUE (tenant_id, invoice_id, kind)
);

GRANT SELECT, INSERT ON invoice_documents TO matthias_app;

ALTER TABLE invoice_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE invoice_documents FORCE ROW LEVEL SECURITY;
DROP POLICY IF EXISTS tenant_isolation ON invoice_documents;
CREATE POLICY tenant_isolation ON invoice_documents
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- The database, not the caller, sets size, checksum and the end of the
-- retention period: the calendar year of issue plus the tenant's retention
-- period for billing records (§ 147 AO, at least ten years).
CREATE OR REPLACE FUNCTION seal_invoice_document() RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    NEW.size_bytes := length(NEW.data);
    NEW.sha256 := encode(sha256(NEW.data), 'hex');
    SELECT make_date(extract(year FROM i.issued_at)::int + t.billing_record_retention_years, 12, 31)
      INTO NEW.retain_until
      FROM invoices i JOIN tenants t ON t.id = i.tenant_id
     WHERE i.tenant_id = NEW.tenant_id AND i.id = NEW.invoice_id AND i.issued_at IS NOT NULL;
    IF NEW.retain_until IS NULL THEN
        RAISE EXCEPTION 'only issued invoices have documents';
    END IF;
    RETURN NEW;
END;
$$;
REVOKE ALL ON FUNCTION seal_invoice_document() FROM PUBLIC;

-- Nobody changes a frozen document, not even the table owner. Deleting it is
-- allowed once its retention period is over, or with its tenant.
CREATE OR REPLACE FUNCTION protect_invoice_document() RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
BEGIN
    IF TG_OP = 'DELETE' AND (OLD.retain_until < current_date
                             OR NOT EXISTS (SELECT 1 FROM tenants WHERE id = OLD.tenant_id)) THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'issued invoice documents cannot be changed or deleted before %', OLD.retain_until
        USING ERRCODE = 'insufficient_privilege';
END;
$$;
REVOKE ALL ON FUNCTION protect_invoice_document() FROM PUBLIC;

CREATE OR REPLACE FUNCTION refuse_invoice_document_truncate() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    RAISE EXCEPTION 'issued invoice documents cannot be truncated' USING ERRCODE = 'insufficient_privilege';
END;
$$;
REVOKE ALL ON FUNCTION refuse_invoice_document_truncate() FROM PUBLIC;

DROP TRIGGER IF EXISTS seal ON invoice_documents;
CREATE TRIGGER seal BEFORE INSERT ON invoice_documents
    FOR EACH ROW EXECUTE FUNCTION seal_invoice_document();
DROP TRIGGER IF EXISTS protect ON invoice_documents;
CREATE TRIGGER protect BEFORE UPDATE OR DELETE ON invoice_documents
    FOR EACH ROW EXECUTE FUNCTION protect_invoice_document();
DROP TRIGGER IF EXISTS refuse_truncate ON invoice_documents;
CREATE TRIGGER refuse_truncate BEFORE TRUNCATE ON invoice_documents
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_invoice_document_truncate();

SELECT track_entity('invoice_documents', 'invoice_document', 'data');

-- Deletes the documents of a client's invoices whose retention period is over,
-- when the client is anonymised. The application role may not delete them.
CREATE OR REPLACE FUNCTION erase_invoice_documents(p_client_id UUID)
RETURNS INTEGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
AS $$
DECLARE
    v_tenant UUID := nullif(current_setting('app.tenant_id', true), '')::uuid;
    v_count INTEGER;
BEGIN
    IF v_tenant IS NULL THEN
        RAISE EXCEPTION 'erase_invoice_documents needs a tenant context';
    END IF;
    DELETE FROM invoice_documents d USING invoices i
    WHERE d.tenant_id = v_tenant AND i.tenant_id = v_tenant AND d.invoice_id = i.id
      AND i.client_id = p_client_id AND d.retain_until < current_date;
    GET DIAGNOSTICS v_count = ROW_COUNT;
    RETURN v_count;
END;
$$;
REVOKE ALL ON FUNCTION erase_invoice_documents(UUID) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION erase_invoice_documents(UUID) TO matthias_app;
