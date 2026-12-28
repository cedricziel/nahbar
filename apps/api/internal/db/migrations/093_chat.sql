-- Staff chat (openspec change "chat"): rooms, selected people, messages,
-- reactions and read state.

-- Deleting a message erases its reactions, and read state serves the person
-- alone, so neither enters the change history. The event trigger reads these
-- rows when the tables are created.
INSERT INTO history_exempt_tables (table_name, reason) VALUES
    ('chat_reactions',   'contents of a message, erased with it'),
    ('chat_read_states', 'read and mute state is for the person alone')
ON CONFLICT (table_name) DO NOTHING;

-- Membership is computed per request from kind: every staff login ("alle"), the
-- holders of role_keys ("rollen") or the people in chat_room_members
-- ("personen").
CREATE TABLE chat_rooms (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name        TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
    purpose     TEXT        NOT NULL DEFAULT '' CHECK (char_length(purpose) <= 200),
    kind        TEXT        NOT NULL CHECK (kind IN ('alle', 'rollen', 'personen')),
    role_keys   TEXT[]      NOT NULL DEFAULT '{}',
    general     BOOLEAN     NOT NULL DEFAULT false,
    -- The number of the room's latest message.
    last_seq    BIGINT      NOT NULL DEFAULT 0,
    archived_at TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chat_rooms_tenant_id_key UNIQUE (tenant_id, id),
    CONSTRAINT chat_rooms_general_stays_open CHECK (NOT general OR (kind = 'alle' AND archived_at IS NULL))
);
CREATE UNIQUE INDEX chat_rooms_general_key ON chat_rooms (tenant_id) WHERE general;

-- The selected people of a room, and whoever took over a room of another kind.
CREATE TABLE chat_room_members (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    room_id    UUID        NOT NULL,
    user_id    UUID        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chat_room_members_room_user_key UNIQUE (room_id, user_id),
    CONSTRAINT chat_room_members_room_fk FOREIGN KEY (tenant_id, room_id)
        REFERENCES chat_rooms (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT chat_room_members_user_fk FOREIGN KEY (tenant_id, user_id)
        REFERENCES users (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX chat_room_members_user_idx ON chat_room_members (tenant_id, user_id);

-- A message, or with event set the note a room keeps about a change of its
-- members: author_id did it, event_user_ids were added or removed, and
-- event_membership is the new kind.
CREATE TABLE chat_messages (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    room_id          UUID        NOT NULL,
    -- Its place in the room, set when it is inserted.
    seq              BIGINT      NOT NULL,
    author_id        UUID,
    parent_id        UUID,
    body             TEXT        NOT NULL DEFAULT '' CHECK (char_length(body) <= 4000),
    mentions         UUID[]      NOT NULL DEFAULT '{}',
    -- The linked visit, and its day, time and service as they were when sent.
    visit_id         UUID,
    visit_start      TIMESTAMPTZ,
    visit_end        TIMESTAMPTZ,
    visit_service    TEXT        NOT NULL DEFAULT '',
    event            TEXT        CHECK (event IN ('members_added', 'members_removed', 'membership_changed', 'taken_over')),
    event_user_ids   UUID[]      NOT NULL DEFAULT '{}',
    event_membership TEXT        NOT NULL DEFAULT '',
    deleted_at       TIMESTAMPTZ,
    deleted_by       UUID,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chat_messages_tenant_id_key UNIQUE (tenant_id, id),
    CONSTRAINT chat_messages_room_id_key UNIQUE (tenant_id, room_id, id),
    CONSTRAINT chat_messages_room_seq_key UNIQUE (tenant_id, room_id, seq),
    CONSTRAINT chat_messages_room_fk FOREIGN KEY (tenant_id, room_id)
        REFERENCES chat_rooms (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT chat_messages_author_fk FOREIGN KEY (tenant_id, author_id)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (author_id),
    -- A reply stays in the room of the message it answers.
    CONSTRAINT chat_messages_parent_fk FOREIGN KEY (tenant_id, room_id, parent_id)
        REFERENCES chat_messages (tenant_id, room_id, id) ON DELETE CASCADE,
    CONSTRAINT chat_messages_visit_fk FOREIGN KEY (tenant_id, visit_id)
        REFERENCES visits (tenant_id, id) ON DELETE SET NULL (visit_id),
    CONSTRAINT chat_messages_deleted_by_fk FOREIGN KEY (tenant_id, deleted_by)
        REFERENCES users (tenant_id, id) ON DELETE SET NULL (deleted_by),
    CONSTRAINT chat_messages_deleted_is_empty CHECK (deleted_at IS NULL OR
        (body = '' AND mentions = '{}' AND visit_id IS NULL AND visit_start IS NULL
         AND visit_end IS NULL AND visit_service = ''))
);
CREATE INDEX chat_messages_author_idx ON chat_messages (tenant_id, author_id);
CREATE INDEX chat_messages_deleted_by_idx ON chat_messages (tenant_id, deleted_by) WHERE deleted_by IS NOT NULL;
CREATE INDEX chat_messages_parent_idx ON chat_messages (parent_id) WHERE parent_id IS NOT NULL;
-- Deleting a visit clears the references to it.
CREATE INDEX chat_messages_visit_idx ON chat_messages (tenant_id, visit_id) WHERE visit_id IS NOT NULL;

CREATE TABLE chat_reactions (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    message_id UUID        NOT NULL,
    user_id    UUID        NOT NULL,
    emoji      TEXT        NOT NULL CHECK (char_length(emoji) BETWEEN 1 AND 16),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chat_reactions_once_key UNIQUE (message_id, user_id, emoji),
    CONSTRAINT chat_reactions_message_fk FOREIGN KEY (tenant_id, message_id)
        REFERENCES chat_messages (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT chat_reactions_user_fk FOREIGN KEY (tenant_id, user_id)
        REFERENCES users (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX chat_reactions_user_idx ON chat_reactions (tenant_id, user_id);

CREATE TABLE chat_read_states (
    id            UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID    NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    room_id       UUID    NOT NULL,
    user_id       UUID    NOT NULL,
    last_read_seq BIGINT  NOT NULL DEFAULT 0,
    muted         BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT chat_read_states_room_user_key UNIQUE (room_id, user_id),
    CONSTRAINT chat_read_states_room_fk FOREIGN KEY (tenant_id, room_id)
        REFERENCES chat_rooms (tenant_id, id) ON DELETE CASCADE,
    CONSTRAINT chat_read_states_user_fk FOREIGN KEY (tenant_id, user_id)
        REFERENCES users (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX chat_read_states_user_idx ON chat_read_states (tenant_id, user_id);

-- Read state is the number of the last message read, so numbers follow commit
-- order: the update locks the room until the message is committed.
CREATE OR REPLACE FUNCTION number_chat_message() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    UPDATE chat_rooms SET last_seq = last_seq + 1
    WHERE tenant_id = NEW.tenant_id AND id = NEW.room_id
    RETURNING last_seq INTO NEW.seq;
    RETURN NEW;
END;
$$;
CREATE TRIGGER chat_messages_number BEFORE INSERT ON chat_messages
    FOR EACH ROW EXECUTE FUNCTION number_chat_message();

-- Rooms are archived, never deleted by the application.
GRANT SELECT, INSERT, UPDATE ON chat_rooms TO matthias_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON chat_room_members, chat_messages, chat_reactions, chat_read_states TO matthias_app;

DO $$
DECLARE
    t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY['chat_rooms', 'chat_room_members', 'chat_messages', 'chat_reactions', 'chat_read_states'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY tenant_isolation ON %I
            USING (tenant_id = nullif(current_setting(''app.tenant_id'', true), '''')::uuid)
            WITH CHECK (tenant_id = nullif(current_setting(''app.tenant_id'', true), '''')::uuid)', t);
    END LOOP;
END
$$;

-- Message text, mentions and the visit reference stay out of the history, or a
-- deleted message would live on there. The message counter of a room stays out,
-- or every message would add a version of its room.
SELECT track_entity('chat_rooms', 'chat_room', 'last_seq');
SELECT track_entity('chat_room_members', 'chat_room_member');
SELECT track_entity('chat_messages', 'chat_message', 'body,mentions,visit_id,visit_start,visit_end,visit_service');
-- Remembers the excluded columns by position, so a rename cannot bring one back.
SELECT track_tenant_tables();

-- Every tenant has the room "Allgemein", however it is created.
CREATE OR REPLACE FUNCTION add_general_chat_room() RETURNS TRIGGER
LANGUAGE plpgsql
SET search_path = public, pg_temp
AS $$
BEGIN
    INSERT INTO chat_rooms (tenant_id, name, kind, general) VALUES (NEW.id, 'Allgemein', 'alle', true);
    RETURN NEW;
END;
$$;
CREATE TRIGGER tenants_general_chat_room AFTER INSERT ON tenants
    FOR EACH ROW EXECUTE FUNCTION add_general_chat_room();
-- Existing tenants get it now. Nobody created these rooms, so they stay out of
-- the change history.
ALTER TABLE chat_rooms DISABLE TRIGGER entity_change;
INSERT INTO chat_rooms (tenant_id, name, kind, general) SELECT id, 'Allgemein', 'alle', true FROM tenants;
ALTER TABLE chat_rooms ENABLE TRIGGER entity_change;

-- Who belongs to a room is computed with every request and leaves out logins
-- that cannot sign in; the function reads under the caller's tenant policy.
GRANT EXECUTE ON FUNCTION user_can_sign_in(UUID) TO matthias_app;

-- Own staff roles keep working with the chat; without this, a login holding
-- only such a role would be no member of any room.
UPDATE roles SET permissions = array_append(permissions, 'chat.nutzen'), updated_at = now()
WHERE kind = 'personal' AND NOT 'chat.nutzen' = ANY (permissions);
