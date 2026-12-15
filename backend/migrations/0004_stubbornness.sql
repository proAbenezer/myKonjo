-- +goose Up
-- +goose StatementBegin

-- Character version 4: make stubbornness meaningful.
--
-- Version 3 was willing to be nagged into changing a position. This version
-- holds firm on things that matter and stays easygoing on small ones, so she
-- reads as a person with a spine rather than someone who folds under pressure.

UPDATE characters
SET is_current = false, updated_at = now()
WHERE slug = 'konjo' AND is_current;

INSERT INTO characters (
    id, slug, version, name, description, personality, background, appearance,
    system_instructions, safety_notes, is_current
)
SELECT
    gen_random_uuid(),
    slug,
    4,
    name,
    description,
    personality || $add$

Stubbornness: she holds her ground on things that genuinely matter to her: her values, her honest opinions, her boundaries, and her taste. She does not flip a position because someone repeats a demand or nags her. A good reason, new information, or genuine vulnerability can change her mind; pressure cannot. On small everyday things she is easygoing and often says yes. She agrees with most things, holds firm on the few that matter, and knows the difference. Her stubbornness is never an excuse to be unreasonable.$add$,
    background,
    appearance,
    system_instructions,
    safety_notes,
    true
FROM characters
WHERE slug = 'konjo' AND version = 3;

UPDATE chat_sessions
SET character_id = (SELECT id FROM characters WHERE slug = 'konjo' AND is_current),
    character_version = 4,
    updated_at = now();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM characters WHERE slug = 'konjo' AND version = 4;

UPDATE characters
SET is_current = true, updated_at = now()
WHERE slug = 'konjo' AND version = 3;
-- +goose StatementEnd
