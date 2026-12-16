package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"time"

	"mykonjo/backend/internal/store"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthenticated    = errors.New("authentication required")
	ErrInvalidEmail       = errors.New("please enter a valid email address")
	ErrWeakPassword       = errors.New("password must be at least 8 characters")
	ErrPasswordTooLong    = errors.New("password must be at most 512 characters")
)

// Session is the credential handed to the browser. Only the token is stored
// client-side; the server keeps its hash.
type Session struct {
	Token     string
	ExpiresAt time.Time
}

type Service struct {
	store      *store.Store
	sessionTTL time.Duration
}

func New(st *store.Store, sessionTTL time.Duration) *Service {
	return &Service{store: st, sessionTTL: sessionTTL}
}

func (s *Service) Register(ctx context.Context, email, password, userAgent, ip string) (store.User, Session, error) {
	email = normalizeEmail(email)
	if err := validate(email, password); err != nil {
		return store.User{}, Session{}, err
	}

	hash, err := HashPassword(password)
	if err != nil {
		return store.User{}, Session{}, err
	}

	user, err := s.store.CreateUser(ctx, email, hash)
	if err != nil {
		return store.User{}, Session{}, err
	}
	return s.issue(ctx, user, userAgent, ip)
}

func (s *Service) Login(ctx context.Context, email, password, userAgent, ip string) (store.User, Session, error) {
	user, err := s.store.UserByEmail(ctx, normalizeEmail(email))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.User{}, Session{}, ErrInvalidCredentials
		}
		return store.User{}, Session{}, err
	}

	ok, err := VerifyPassword(password, user.PasswordHash)
	if err != nil || !ok {
		return store.User{}, Session{}, ErrInvalidCredentials
	}
	return s.issue(ctx, user, userAgent, ip)
}

func (s *Service) Authenticate(ctx context.Context, token string) (store.User, error) {
	if token == "" {
		return store.User{}, ErrUnauthenticated
	}
	user, err := s.store.SessionUser(ctx, hashToken(token))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return store.User{}, ErrUnauthenticated
		}
		return store.User{}, err
	}
	return user, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.store.RevokeAuthSession(ctx, hashToken(token))
}

func (s *Service) issue(ctx context.Context, user store.User, userAgent, ip string) (store.User, Session, error) {
	token, hash, err := newToken()
	if err != nil {
		return store.User{}, Session{}, err
	}

	expiresAt := time.Now().Add(s.sessionTTL)
	if err := s.store.CreateAuthSession(ctx, user.ID, hash, expiresAt, userAgent, ip); err != nil {
		return store.User{}, Session{}, err
	}

	return user, Session{Token: token, ExpiresAt: expiresAt}, nil
}

func newToken() (string, []byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))
	return token, sum[:], nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validate(email, password string) error {
	// ParseAddress also accepts "Konjo <a@b.com>"; require the bare address so
	// what we store is what the user can sign in with.
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return ErrInvalidEmail
	}
	if len(password) < 8 {
		return ErrWeakPassword
	}
	if len(password) > 512 {
		return ErrPasswordTooLong
	}
	return nil
}
