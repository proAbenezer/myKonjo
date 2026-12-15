package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("not found")

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

type Character struct {
	ID                 uuid.UUID
	Slug               string
	Version            int
	Name               string
	Description        string
	Personality        string
	Background         string
	Appearance         string
	SystemInstructions string
	SafetyNotes        string
}

type Session struct {
	ID               uuid.UUID
	CharacterID      uuid.UUID
	CharacterVersion int
	Mode             string
}

type Message struct {
	ID      uuid.UUID
	Role    string
	Content string
	Actions []string
}

const defaultCharacterSlug = "konjo"

// CurrentCharacter returns the current version of the seeded character.
func (s *Store) CurrentCharacter(ctx context.Context) (Character, error) {
	const q = `
		SELECT id, slug, version, name, description, personality, background,
		       appearance, system_instructions, safety_notes
		FROM characters
		WHERE slug = $1 AND is_current
		LIMIT 1`

	var c Character
	err := s.pool.QueryRow(ctx, q, defaultCharacterSlug).Scan(
		&c.ID, &c.Slug, &c.Version, &c.Name, &c.Description, &c.Personality,
		&c.Background, &c.Appearance, &c.SystemInstructions, &c.SafetyNotes,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Character{}, fmt.Errorf("%w: character %q", ErrNotFound, defaultCharacterSlug)
	}
	return c, err
}

func (s *Store) CreateSession(ctx context.Context, characterID uuid.UUID, characterVersion int, mode string) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	const q = `
		INSERT INTO chat_sessions (id, character_id, character_version, interaction_mode)
		VALUES ($1, $2, $3, $4)`
	if _, err := s.pool.Exec(ctx, q, id, characterID, characterVersion, mode); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (s *Store) Session(ctx context.Context, id uuid.UUID) (Session, error) {
	const q = `
		SELECT id, character_id, character_version, interaction_mode
		FROM chat_sessions WHERE id = $1`
	var out Session
	err := s.pool.QueryRow(ctx, q, id).Scan(&out.ID, &out.CharacterID, &out.CharacterVersion, &out.Mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	return out, err
}

// RecentMessages returns completed history in chronological order, including
// any physical actions stored in metadata so roleplay stays continuous.
func (s *Store) RecentMessages(ctx context.Context, sessionID uuid.UUID, limit int) ([]Message, error) {
	const q = `
		SELECT id, role, content, metadata
		FROM messages
		WHERE session_id = $1 AND status = 'complete' AND deleted_at IS NULL
		ORDER BY seq DESC
		LIMIT $2`

	rows, err := s.pool.Query(ctx, q, sessionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Message
	for rows.Next() {
		var m Message
		var meta []byte
		if err := rows.Scan(&m.ID, &m.Role, &m.Content, &meta); err != nil {
			return nil, err
		}
		m.Actions = actionsFromMetadata(meta)
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func actionsFromMetadata(meta []byte) []string {
	if len(meta) == 0 {
		return nil
	}
	var payload struct {
		Actions []string `json:"actions"`
	}
	if err := json.Unmarshal(meta, &payload); err != nil {
		return nil
	}
	return payload.Actions
}

// SessionHistory returns completed messages in chronological order, taking the
// newest limit messages so long conversations still show the recent part.
func (s *Store) SessionHistory(ctx context.Context, sessionID uuid.UUID, limit int) ([]Message, error) {
	const q = `
		SELECT id, role, content
		FROM (
			SELECT id, role, content, seq
			FROM messages
			WHERE session_id = $1 AND status = 'complete' AND deleted_at IS NULL
			ORDER BY seq DESC
			LIMIT $2
		) recent
		ORDER BY seq ASC`

	rows, err := s.pool.Query(ctx, q, sessionID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.Role, &m.Content); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) InsertMessage(ctx context.Context, sessionID uuid.UUID, role, content, status string) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	const q = `
		INSERT INTO messages (id, session_id, role, content, status)
		VALUES ($1, $2, $3, $4, $5)`
	if _, err := s.pool.Exec(ctx, q, id, sessionID, role, content, status); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (s *Store) UpdateMessage(ctx context.Context, id uuid.UUID, content, status string, metadata any) error {
	const q = `
		UPDATE messages
		SET content = $2, status = $3, metadata = $4::jsonb, updated_at = now()
		WHERE id = $1`
	_, err := s.pool.Exec(ctx, q, id, content, status, metadata)
	return err
}

func (s *Store) TouchSession(ctx context.Context, id uuid.UUID) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, _ = s.pool.Exec(ctx, `UPDATE chat_sessions SET updated_at = now() WHERE id = $1`, id)
}
