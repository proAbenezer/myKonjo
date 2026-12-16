-- +goose Up
-- +goose StatementBegin

-- Phase 4: conversation management.
--
-- Sessions are soft-deleted so a user removing a conversation does not destroy
-- the messages behind it, which usage records and audit trails depend on.

ALTER TABLE chat_sessions ADD COLUMN deleted_at timestamptz;

-- The conversation list orders by recency, always filtered by owner.
CREATE INDEX chat_sessions_user_updated_idx
    ON chat_sessions (user_id, updated_at DESC)
    WHERE deleted_at IS NULL;

-- Sessions created before Phase 4 have empty titles. Backfill from the first
-- user message so the list is not a column of blanks.
UPDATE chat_sessions c
SET title = COALESCE((
    SELECT left(m.content, 60)
    FROM messages m
    WHERE m.session_id = c.id
      AND m.role = 'user'
      AND m.status = 'complete'
      AND m.deleted_at IS NULL
    ORDER BY m.seq ASC
    LIMIT 1
), '')
WHERE c.title = '';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS chat_sessions_user_updated_idx;
ALTER TABLE chat_sessions DROP COLUMN IF EXISTS deleted_at;
-- +goose StatementEnd
