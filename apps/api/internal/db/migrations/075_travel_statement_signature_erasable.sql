-- Anonymising an employee drops the handwritten signature from the retained
-- statement but keeps the day it was signed: an image is only ever there for a
-- signed statement, while a signed statement may lose it.

ALTER TABLE travel_statements DROP CONSTRAINT travel_statements_signature_check;
ALTER TABLE travel_statements
    ADD CONSTRAINT travel_statements_signature_check
        CHECK (signed_at IS NOT NULL OR signature_data = '');
