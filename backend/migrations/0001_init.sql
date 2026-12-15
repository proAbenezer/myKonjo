-- +goose Up
-- +goose StatementBegin

-- Prototype schema: characters, sessions, messages.
-- users, relationships, and auth tables arrive in the authentication phase.

CREATE TABLE characters (
    id                  uuid PRIMARY KEY,
    slug                text        NOT NULL,
    version             integer     NOT NULL DEFAULT 1,
    name                text        NOT NULL,
    description         text        NOT NULL DEFAULT '',
    personality         text        NOT NULL DEFAULT '',
    background          text        NOT NULL DEFAULT '',
    appearance          text        NOT NULL DEFAULT '',
    avatar_path         text,
    system_instructions text        NOT NULL DEFAULT '',
    safety_notes        text        NOT NULL DEFAULT '',
    is_current          boolean     NOT NULL DEFAULT false,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (slug, version)
);

-- Exactly one current version per character slug.
CREATE UNIQUE INDEX characters_one_current_per_slug
    ON characters (slug)
    WHERE is_current;

CREATE TABLE chat_sessions (
    id                uuid PRIMARY KEY,
    character_id      uuid        NOT NULL REFERENCES characters (id),
    character_version integer     NOT NULL,
    title             text        NOT NULL DEFAULT '',
    interaction_mode  text        NOT NULL DEFAULT 'romantic'
        CHECK (interaction_mode IN ('romantic', 'casual', 'playful', 'supportive', 'roleplay')),
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX chat_sessions_created_idx ON chat_sessions (created_at DESC);

CREATE TABLE messages (
    id                uuid PRIMARY KEY,
    session_id        uuid        NOT NULL REFERENCES chat_sessions (id) ON DELETE CASCADE,
    seq               bigint      GENERATED ALWAYS AS IDENTITY,
    role              text        NOT NULL CHECK (role IN ('user', 'assistant')),
    content           text        NOT NULL DEFAULT '',
    status            text        NOT NULL DEFAULT 'complete'
        CHECK (status IN ('pending', 'streaming', 'complete', 'failed', 'cancelled')),
    parent_message_id uuid        REFERENCES messages (id),
    metadata          jsonb,
    token_count       integer,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    deleted_at        timestamptz
);

CREATE UNIQUE INDEX messages_seq_idx ON messages (seq);
CREATE INDEX messages_session_seq_idx ON messages (session_id, seq);
CREATE INDEX messages_streaming_idx ON messages (session_id) WHERE status = 'streaming';

-- Seed the prototype character. Replace the content with the real definition.
INSERT INTO characters (
    id, slug, version, name, description, personality, background,
    appearance, system_instructions, safety_notes, is_current
) VALUES (
    gen_random_uuid(),
    'konjo',
    1,
    'Konjo',
    'A fictional anime-style companion.',
    'Warm, playful, curious, and a little teasing. Speaks casually and affectionately.',
    'Placeholder background. Replace with the real character definition.',
    'Placeholder appearance. Replace with the real description.',
    'Stay in character. Keep replies conversational and reasonably short.',
    'Fictional character. Adult. No medical, legal, or crisis advice.',
    true
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS chat_sessions;
DROP TABLE IF EXISTS characters;
-- +goose StatementEnd
