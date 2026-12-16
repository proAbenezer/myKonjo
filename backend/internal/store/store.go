package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already registered")
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return User{}, err
	}

	const q = `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING created_at`

	var createdAt time.Time
	err = s.pool.QueryRow(ctx, q, id, email, passwordHash).Scan(&createdAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, ErrEmailTaken
		}
		return User{}, err
	}

	return User{ID: id, Email: email, PasswordHash: passwordHash, CreatedAt: createdAt}, nil
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	const q = `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE lower(email) = lower($1)`
	return s.scanUser(s.pool.QueryRow(ctx, q, email))
}

func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (User, error) {
	const q = `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE id = $1`
	return s.scanUser(s.pool.QueryRow(ctx, q, id))
}

func (s *Store) scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) CreateAuthSession(ctx context.Context, userID uuid.UUID, tokenHash []byte, expiresAt time.Time, userAgent, ip string) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	const q = `
		INSERT INTO auth_sessions (id, user_id, token_hash, expires_at, user_agent, ip)
		VALUES ($1, $2, $3, $4, $5, $6)`
	_, err = s.pool.Exec(ctx, q, id, userID, tokenHash, expiresAt, userAgent, ip)
	return err
}

// SessionUser resolves an active session token to its user.
func (s *Store) SessionUser(ctx context.Context, tokenHash []byte) (User, error) {
	const q = `
		SELECT u.id, u.email, u.password_hash, u.created_at
		FROM auth_sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > now()`
	return s.scanUser(s.pool.QueryRow(ctx, q, tokenHash))
}

func (s *Store) RevokeAuthSession(ctx context.Context, tokenHash []byte) error {
	const q = `
		UPDATE auth_sessions
		SET revoked_at = now()
		WHERE token_hash = $1 AND revoked_at IS NULL`
	_, err := s.pool.Exec(ctx, q, tokenHash)
	return err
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

// Conversation is a session as the conversation list sees it: enough to render
// a sidebar entry without loading any messages.
type Conversation struct {
	ID        uuid.UUID
	Title     string
	Mode      string
	Preview   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Conversations returns the user's conversations, most recently updated first.
// The preview is the newest complete message, which is what makes a list
// readable without a second round trip per row.
func (s *Store) Conversations(ctx context.Context, userID uuid.UUID) ([]Conversation, error) {
	const q = `
		SELECT c.id, c.title, c.interaction_mode, c.created_at, c.updated_at,
		       COALESCE((
		           SELECT left(m.content, 200)
		           FROM messages m
		           WHERE m.session_id = c.id
		             AND m.status = 'complete'
		             AND m.deleted_at IS NULL
		           ORDER BY m.seq DESC
		           LIMIT 1
		       ), '') AS preview
		FROM chat_sessions c
		WHERE c.user_id = $1
		  AND c.deleted_at IS NULL
		ORDER BY c.updated_at DESC
		LIMIT 200`

	rows, err := s.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Conversation
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.Title, &c.Mode, &c.CreatedAt, &c.UpdatedAt, &c.Preview); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// TitleSession sets a conversation title, scoped to its owner.
func (s *Store) TitleSession(ctx context.Context, userID, id uuid.UUID, title string) error {
	const q = `
		UPDATE chat_sessions
		SET title = $3, updated_at = now()
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`

	tag, err := s.pool.Exec(ctx, q, id, userID, title)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteSession soft-deletes a conversation. Messages are kept so usage records
// and audit trails survive, matching the messages.deleted_at design.
func (s *Store) DeleteSession(ctx context.Context, userID, id uuid.UUID) error {
	const q = `
		UPDATE chat_sessions
		SET deleted_at = now(), updated_at = now()
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`

	tag, err := s.pool.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Profile is the user's own account information.
type Profile struct {
	DisplayName string
	Description string
	Interests   []string
	Preferences string
	UpdatedAt   time.Time
}

// Relationship is one user's configuration of their companion. The character
// definition stays immutable; everything user-specific lives here.
type Relationship struct {
	ID                       uuid.UUID
	UserID                   uuid.UUID
	CharacterID              uuid.UUID
	CharacterVersion         int
	Type                     string
	Traits                   []string
	Dynamics                 []string
	CommunicationPreferences string
	CustomDescription        string
	CustomInstructions       string
	UpdatedAt                time.Time
}

// Profile returns the user's profile, or an empty one when they have not
// filled it in yet. A missing profile is a valid state, not an error.
func (s *Store) Profile(ctx context.Context, userID uuid.UUID) (Profile, error) {
	const q = `
		SELECT display_name, description, interests, preferences, updated_at
		FROM user_profiles
		WHERE user_id = $1`

	var p Profile
	err := s.pool.QueryRow(ctx, q, userID).Scan(
		&p.DisplayName, &p.Description, &p.Interests, &p.Preferences, &p.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{Interests: []string{}}, nil
	}
	if err != nil {
		return Profile{}, err
	}
	return p, nil
}

func (s *Store) UpsertProfile(ctx context.Context, userID uuid.UUID, p Profile) (Profile, error) {
	const q = `
		INSERT INTO user_profiles (user_id, display_name, description, interests, preferences)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET
			display_name = EXCLUDED.display_name,
			description  = EXCLUDED.description,
			interests    = EXCLUDED.interests,
			preferences  = EXCLUDED.preferences,
			updated_at   = now()
		RETURNING display_name, description, interests, preferences, updated_at`

	var out Profile
	err := s.pool.QueryRow(ctx, q, userID, p.DisplayName, p.Description, p.Interests, p.Preferences).Scan(
		&out.DisplayName, &out.Description, &out.Interests, &out.Preferences, &out.UpdatedAt,
	)
	if err != nil {
		return Profile{}, err
	}
	return out, nil
}

const relationshipColumns = `
	id, user_id, character_id, character_version, relationship_type,
	selected_traits, dynamics, communication_preferences,
	custom_description, custom_instructions, updated_at`

func scanRelationship(row pgx.Row) (Relationship, error) {
	var r Relationship
	err := row.Scan(
		&r.ID, &r.UserID, &r.CharacterID, &r.CharacterVersion, &r.Type,
		&r.Traits, &r.Dynamics, &r.CommunicationPreferences,
		&r.CustomDescription, &r.CustomInstructions, &r.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Relationship{}, ErrNotFound
	}
	return r, err
}

func (s *Store) Relationship(ctx context.Context, userID uuid.UUID) (Relationship, error) {
	const q = `SELECT ` + relationshipColumns + ` FROM relationships WHERE user_id = $1`
	return scanRelationship(s.pool.QueryRow(ctx, q, userID))
}

// EnsureRelationship returns the user's relationship, creating it against the
// current character version on first use. Registration does not seed one, so an
// account made before Phase 3 still works.
func (s *Store) EnsureRelationship(ctx context.Context, userID, characterID uuid.UUID, characterVersion int) (Relationship, error) {
	const insert = `
		INSERT INTO relationships (id, user_id, character_id, character_version)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO NOTHING`

	id, err := uuid.NewV7()
	if err != nil {
		return Relationship{}, err
	}
	if _, err := s.pool.Exec(ctx, insert, id, userID, characterID, characterVersion); err != nil {
		return Relationship{}, err
	}
	return s.Relationship(ctx, userID)
}

// UpdateRelationship writes the user-controlled fields. Identity columns
// (character and version) are deliberately not updatable here: adopting a new
// character version is a separate product decision.
func (s *Store) UpdateRelationship(ctx context.Context, userID uuid.UUID, r Relationship) (Relationship, error) {
	const q = `
		UPDATE relationships SET
			selected_traits          = $2,
			dynamics                 = $3,
			communication_preferences = $4,
			custom_description       = $5,
			custom_instructions      = $6,
			updated_at               = now()
		WHERE user_id = $1
		RETURNING ` + relationshipColumns

	return scanRelationship(s.pool.QueryRow(ctx, q,
		userID, r.Traits, r.Dynamics, r.CommunicationPreferences,
		r.CustomDescription, r.CustomInstructions,
	))
}

type Message struct {
	ID      uuid.UUID
	Role    string
	Content string
	Actions []string
	// Emotion is the avatar tag recorded in metadata, empty for older rows.
	Emotion string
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

func (s *Store) CreateSession(ctx context.Context, userID, relationshipID, characterID uuid.UUID, characterVersion int, mode string) (uuid.UUID, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	const q = `
		INSERT INTO chat_sessions (id, user_id, relationship_id, character_id, character_version, interaction_mode)
		VALUES ($1, $2, $3, $4, $5, $6)`
	if _, err := s.pool.Exec(ctx, q, id, userID, relationshipID, characterID, characterVersion, mode); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func (s *Store) Session(ctx context.Context, userID, id uuid.UUID) (Session, error) {
	const q = `
		SELECT id, character_id, character_version, interaction_mode
		FROM chat_sessions
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`
	var out Session
	err := s.pool.QueryRow(ctx, q, id, userID).Scan(&out.ID, &out.CharacterID, &out.CharacterVersion, &out.Mode)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrNotFound
	}
	return out, err
}

// TitleIfEmpty names a conversation from its first message. It never overwrites
// a title the user set, which is why it is a conditional UPDATE rather than a
// read-then-write.
func (s *Store) TitleIfEmpty(ctx context.Context, id uuid.UUID, title string) error {
	const q = `
		UPDATE chat_sessions
		SET title = $2
		WHERE id = $1 AND title = '' AND deleted_at IS NULL`
	_, err := s.pool.Exec(ctx, q, id, title)
	return err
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
		SELECT id, role, content, metadata
		FROM (
			SELECT id, role, content, metadata, seq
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
		var meta []byte
		if err := rows.Scan(&m.ID, &m.Role, &m.Content, &meta); err != nil {
			return nil, err
		}
		m.Emotion = emotionFromMetadata(meta)
		out = append(out, m)
	}
	return out, rows.Err()
}

// emotionFromMetadata reads the avatar tag stored alongside a message.
func emotionFromMetadata(meta []byte) string {
	if len(meta) == 0 {
		return ""
	}
	var payload struct {
		Emotion string `json:"emotion"`
	}
	if err := json.Unmarshal(meta, &payload); err != nil {
		return ""
	}
	return payload.Emotion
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
