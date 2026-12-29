-- Read state of threads and the moment a person last opened a room or a thread.

-- Like the read state of rooms, that of threads serves the person alone.
INSERT INTO history_exempt_tables (table_name, reason) VALUES
    ('chat_thread_read_states', 'read state is for the person alone')
ON CONFLICT (table_name) DO NOTHING;

-- A poll of a room stays out of the access log only for someone who has opened
-- the room, which the log holds.
ALTER TABLE chat_read_states ADD COLUMN opened_at TIMESTAMPTZ;

-- message_id is the message the replies answer.
CREATE TABLE chat_thread_read_states (
    id            UUID   PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID   NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    room_id       UUID   NOT NULL,
    message_id    UUID   NOT NULL,
    user_id       UUID   NOT NULL,
    last_read_seq BIGINT NOT NULL DEFAULT 0,
    opened_at     TIMESTAMPTZ,
    CONSTRAINT chat_thread_read_states_message_user_key UNIQUE (message_id, user_id),
    CONSTRAINT chat_thread_read_states_message_fk FOREIGN KEY (tenant_id, room_id, message_id)
        REFERENCES chat_messages (tenant_id, room_id, id) ON DELETE CASCADE,
    CONSTRAINT chat_thread_read_states_user_fk FOREIGN KEY (tenant_id, user_id)
        REFERENCES users (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX chat_thread_read_states_user_idx ON chat_thread_read_states (tenant_id, user_id);

GRANT SELECT, INSERT, UPDATE, DELETE ON chat_thread_read_states TO matthias_app;
ALTER TABLE chat_thread_read_states ENABLE ROW LEVEL SECURITY;
ALTER TABLE chat_thread_read_states FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON chat_thread_read_states
    USING (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = nullif(current_setting('app.tenant_id', true), '')::uuid);

-- The counters look for the messages that name a person.
CREATE INDEX chat_messages_named_idx ON chat_messages (tenant_id, room_id, seq) WHERE cardinality(mentions) > 0;
