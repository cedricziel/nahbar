-- A mention is stored without the name it was written with: mention_at holds,
-- for each entry of mentions, the UTF-16 position in body where the "@" and the
-- name belong. The name of the day is put back when the message is read, so an
-- erased person's name does not stay behind where they were mentioned.
ALTER TABLE chat_messages ADD COLUMN mention_at INT[] NOT NULL DEFAULT '{}';
ALTER TABLE chat_messages ADD CONSTRAINT chat_messages_mentions_placed
    CHECK (cardinality(mention_at) = cardinality(mentions));

-- Like the text and the mentions, the positions stay out of the history.
SELECT track_entity('chat_messages', 'chat_message', 'body,mentions,mention_at,visit_id,visit_start,visit_end,visit_service');
SELECT track_tenant_tables();
