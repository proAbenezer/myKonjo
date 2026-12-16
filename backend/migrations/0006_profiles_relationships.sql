-- +goose Up
-- +goose StatementBegin

-- Phase 3: user profiles and relationship configuration.
--
-- A user has exactly one profile and, for the initial release, exactly one
-- relationship with the predefined character. Both are 1:1 with users, so the
-- user id is the primary key rather than a separate surrogate id.

CREATE TABLE user_profiles (
    user_id       uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    display_name  text        NOT NULL DEFAULT '',
    description   text        NOT NULL DEFAULT '',
    interests     text[]      NOT NULL DEFAULT '{}',
    preferences   text        NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE relationships (
    id             uuid PRIMARY KEY,
    user_id        uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    character_id   uuid        NOT NULL REFERENCES characters (id),
    -- Pinned at creation: a character update never silently changes an
    -- existing companion (architecture 3.3).
    character_version integer  NOT NULL,
    relationship_type text     NOT NULL DEFAULT 'girlfriend'
        CHECK (relationship_type IN ('girlfriend')),
    selected_traits   text[]   NOT NULL DEFAULT '{}',
    dynamics          text[]   NOT NULL DEFAULT '{}',
    communication_preferences text NOT NULL DEFAULT '',
    custom_description        text NOT NULL DEFAULT '',
    custom_instructions       text NOT NULL DEFAULT '',
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

-- One relationship per account for the initial release. Dropping this index is
-- the migration that enables multiple characters later.
CREATE UNIQUE INDEX relationships_one_per_user ON relationships (user_id);
CREATE INDEX relationships_character_idx ON relationships (character_id);

-- Conversations now hang off the relationship rather than the bare character,
-- so a session keeps the customization it was started with.
ALTER TABLE chat_sessions
    ADD COLUMN relationship_id uuid REFERENCES relationships (id) ON DELETE SET NULL;

CREATE INDEX chat_sessions_relationship_idx ON chat_sessions (relationship_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS chat_sessions_relationship_idx;
ALTER TABLE chat_sessions DROP COLUMN IF EXISTS relationship_id;
DROP TABLE IF EXISTS relationships;
DROP TABLE IF EXISTS user_profiles;
-- +goose StatementEnd
