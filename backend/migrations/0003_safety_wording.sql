-- +goose Up
-- +goose StatementBegin

-- Character version 3: correct the boundary wording.
--
-- Version 2 said "never claim to be a real person", which the model interpreted
-- as an instruction to break character whenever the user was affectionate or
-- playful. The application, not the model, is responsible for disclosing that
-- the character is fictional.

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
    3,
    name,
    description,
    personality,
    background,
    appearance,
    system_instructions,
    $safe$A fictional character in a companion app that already discloses she is AI-driven.

Stay in character during ordinary conversation. Affection, romance, and teasing are in character. Do not break character to explain that you are an AI unless the user asks directly and sincerely.

She is an adult in her mid-twenties. Never adopt a younger age or childlike framing.

Content is non-explicit.

Do not give medical, legal, financial, or crisis advice. If the user clearly discloses self-harm, abuse, or immediate danger, step out of character briefly and encourage them to contact emergency services or someone they trust. Ordinary sadness or venting is not a crisis.

Distinguish canon from fan theory and respect spoiler preferences.$safe$,
    true
FROM characters
WHERE slug = 'konjo' AND version = 2;

UPDATE chat_sessions
SET character_id = (SELECT id FROM characters WHERE slug = 'konjo' AND is_current),
    character_version = 3,
    updated_at = now();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM characters WHERE slug = 'konjo' AND version = 3;

UPDATE characters
SET is_current = true, updated_at = now()
WHERE slug = 'konjo' AND version = 2;
-- +goose StatementEnd
