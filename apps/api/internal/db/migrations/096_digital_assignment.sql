-- Abtretungserklärung digital unterschreiben (openspec change
-- "abtretung-bei-unterschrift"). The office prepares the declaration with its
-- text, the client signs it. The signed PDF is a client_documents row.
ALTER TABLE assignment_declarations DROP CONSTRAINT assignment_declarations_source_check;
ALTER TABLE assignment_declarations
    ADD COLUMN text       TEXT NOT NULL DEFAULT '',
    ADD COLUMN signed_at  TIMESTAMPTZ,
    ADD COLUMN signed_via TEXT CHECK (signed_via IN ('own_login', 'office_device')),
    ADD CONSTRAINT assignment_declarations_source CHECK (
        (source = 'paper' AND text = '' AND signed_at IS NULL AND signed_via IS NULL)
        OR (source = 'digital' AND text <> '' AND valid_from IS NOT NULL AND num_nulls(signed_at, signed_via) IN (0, 2)));

-- The handler deletes only what nobody signed.
GRANT DELETE ON assignment_declarations TO matthias_app;

-- What the client signed stays: only its end moves. The document goes with the
-- client's other documents at the end of the retention.
CREATE FUNCTION keep_signed_declaration() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.signed_at IS NOT NULL
       AND ((NEW.client_id, NEW.budget, NEW.source, NEW.valid_from, NEW.text, NEW.signed_at, NEW.signed_via)
            IS DISTINCT FROM (OLD.client_id, OLD.budget, OLD.source, OLD.valid_from, OLD.text, OLD.signed_at, OLD.signed_via)
            OR (NEW.document_id IS NOT NULL AND NEW.document_id IS DISTINCT FROM OLD.document_id)) THEN
        RAISE EXCEPTION 'a signed assignment declaration cannot be changed';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER keep_signed_declaration BEFORE UPDATE ON assignment_declarations
    FOR EACH ROW EXECUTE FUNCTION keep_signed_declaration();

-- A declaration counts once it is signed; on paper it always is.
CREATE OR REPLACE FUNCTION assignment_covers(p_client_id UUID, p_budget TEXT, p_from DATE, p_until DATE) RETURNS BOOLEAN AS $$
    SELECT COALESCE(range_agg(daterange(d.valid_from, d.valid_until, '[]')) @> daterange(p_from, p_until, '[]'), false)
    FROM assignment_declarations d
    WHERE d.client_id = p_client_id AND d.budget = p_budget AND (d.source = 'paper' OR d.signed_at IS NOT NULL)
$$ LANGUAGE SQL STABLE;
