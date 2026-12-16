package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"

	"mykonjo/backend/internal/ai"
	"mykonjo/backend/internal/auth"
	"mykonjo/backend/internal/config"
	"mykonjo/backend/internal/store"
)

type Server struct {
	cfg      config.Config
	store    *store.Store
	provider ai.Provider
	auth     *auth.Service
	log      *slog.Logger
}

func New(cfg config.Config, st *store.Store, provider ai.Provider, authSvc *auth.Service, log *slog.Logger) *Server {
	return &Server{cfg: cfg, store: st, provider: provider, auth: authSvc, log: log}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(cors(s.cfg))

	r.Get("/healthz", s.handleHealth)
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", s.handleRegister)
		r.Post("/auth/login", s.handleLogin)
		r.Post("/auth/logout", s.handleLogout)

		r.Group(func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Get("/auth/me", s.handleMe)
			r.Get("/profile", s.handleGetProfile)
			r.Put("/profile", s.handlePutProfile)
			r.Get("/relationship", s.handleGetRelationship)
			r.Put("/relationship", s.handlePutRelationship)
			r.Get("/catalog", s.handleCatalog)
			r.Get("/conversations", s.handleConversations)
			r.Patch("/conversations/{id}", s.handleRenameConversation)
			r.Delete("/conversations/{id}", s.handleDeleteConversation)
			r.Post("/chat", s.handleChat)
			r.Get("/sessions/{id}/messages", s.handleSessionMessages)
		})
	})
	return r
}

func (s *Server) handleSessionMessages(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}

	ctx := r.Context()
	session, err := s.store.Session(ctx, userFrom(ctx).ID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		s.log.Error("load session", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load session")
		return
	}

	messages, err := s.store.SessionHistory(ctx, id, 500)
	if err != nil {
		s.log.Error("load session history", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load history")
		return
	}

	type messageJSON struct {
		ID      string `json:"id"`
		Role    string `json:"role"`
		Content string `json:"content"`
		// Emotion drives the avatar; empty when the row predates tagging.
		Emotion string `json:"emotion,omitempty"`
	}

	out := make([]messageJSON, 0, len(messages))
	for _, m := range messages {
		out = append(out, messageJSON{ID: m.ID.String(), Role: m.Role, Content: m.Content, Emotion: m.Emotion})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"session_id": id.String(),
		"mode":       session.Mode,
		"messages":   out,
	})
}

func cors(cfg config.Config) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(cfg.CORSOrigins))
	for _, origin := range cfg.CORSOrigins {
		allowed[origin] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			w.Header().Add("Vary", "Origin")
			if origin != "" && allowed[origin] {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

type ctxKey int

const userCtxKey ctxKey = 0

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(s.cfg.CookieName)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		user, err := s.auth.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}

		ctx := context.WithValue(r.Context(), userCtxKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func userFrom(ctx context.Context) store.User {
	user, _ := ctx.Value(userCtxKey).(store.User)
	return user
}

type credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var body credentials
	if !decodeJSON(w, r, &body) {
		return
	}

	user, session, err := s.auth.Register(r.Context(), body.Email, body.Password, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		s.writeAuthError(w, err)
		return
	}

	s.setSessionCookie(w, session)
	writeJSON(w, http.StatusCreated, map[string]any{"user": userPayload(user)})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body credentials
	if !decodeJSON(w, r, &body) {
		return
	}

	user, session, err := s.auth.Login(r.Context(), body.Email, body.Password, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		s.writeAuthError(w, err)
		return
	}

	s.setSessionCookie(w, session)
	writeJSON(w, http.StatusOK, map[string]any{"user": userPayload(user)})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(s.cfg.CookieName); err == nil {
		if err := s.auth.Logout(r.Context(), cookie.Value); err != nil {
			s.log.Warn("revoke session", "err", err)
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]string{"status": "signed out"})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"user": userPayload(userFrom(r.Context()))})
}

// --- Profile ---------------------------------------------------------------

const (
	maxTextRunes = 4000
	maxInterests = 20
	maxTraitText = 40
)

type profilePayload struct {
	DisplayName string   `json:"display_name"`
	Description string   `json:"description"`
	Interests   []string `json:"interests"`
	Preferences string   `json:"preferences"`
}

func (p profilePayload) toStore() store.Profile {
	return store.Profile{
		DisplayName: strings.TrimSpace(p.DisplayName),
		Description: strings.TrimSpace(p.Description),
		Interests:   cleanList(p.Interests, maxInterests, 60),
		Preferences: strings.TrimSpace(p.Preferences),
	}
}

func profileJSON(p store.Profile) profilePayload {
	interests := p.Interests
	if interests == nil {
		interests = []string{}
	}
	return profilePayload{
		DisplayName: p.DisplayName,
		Description: p.Description,
		Interests:   interests,
		Preferences: p.Preferences,
	}
}

func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.Profile(r.Context(), userFrom(r.Context()).ID)
	if err != nil {
		s.log.Error("load profile", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load profile")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profileJSON(p)})
}

func (s *Server) handlePutProfile(w http.ResponseWriter, r *http.Request) {
	var body profilePayload
	if !decodeJSON(w, r, &body) {
		return
	}
	in := body.toStore()
	if err := validateProfile(in); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	p, err := s.store.UpsertProfile(r.Context(), userFrom(r.Context()).ID, in)
	if err != nil {
		s.log.Error("save profile", "err", err)
		writeError(w, http.StatusInternalServerError, "could not save profile")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profileJSON(p)})
}

func validateProfile(p store.Profile) error {
	switch {
	case utf8.RuneCountInString(p.DisplayName) > 80:
		return errors.New("display name is too long")
	case utf8.RuneCountInString(p.Description) > maxTextRunes:
		return errors.New("description is too long")
	case utf8.RuneCountInString(p.Preferences) > maxTextRunes:
		return errors.New("preferences are too long")
	case len(p.Interests) > maxInterests:
		return fmt.Errorf("at most %d interests", maxInterests)
	}
	for _, interest := range p.Interests {
		if utf8.RuneCountInString(interest) > 60 {
			return errors.New("each interest must be 60 characters or fewer")
		}
	}
	return nil
}

// --- Relationship ----------------------------------------------------------

type relationshipPayload struct {
	RelationshipType         string   `json:"relationship_type"`
	Traits                   []string `json:"traits"`
	Dynamics                 []string `json:"dynamics"`
	CommunicationPreferences string   `json:"communication_preferences"`
	CustomDescription        string   `json:"custom_description"`
	CustomInstructions       string   `json:"custom_instructions"`
}

func relationshipJSON(r store.Relationship) relationshipPayload {
	traits := r.Traits
	if traits == nil {
		traits = []string{}
	}
	dynamics := r.Dynamics
	if dynamics == nil {
		dynamics = []string{}
	}
	return relationshipPayload{
		RelationshipType:         r.Type,
		Traits:                   traits,
		Dynamics:                 dynamics,
		CommunicationPreferences: r.CommunicationPreferences,
		CustomDescription:        r.CustomDescription,
		CustomInstructions:       r.CustomInstructions,
	}
}

// relationship returns the user's relationship, creating it lazily for accounts
// that predate Phase 3.
func (s *Server) relationship(ctx context.Context, userID uuid.UUID) (store.Relationship, error) {
	rel, err := s.store.Relationship(ctx, userID)
	if err == nil {
		return rel, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return store.Relationship{}, err
	}

	char, err := s.store.CurrentCharacter(ctx)
	if err != nil {
		return store.Relationship{}, err
	}
	return s.store.EnsureRelationship(ctx, userID, char.ID, char.Version)
}

func (s *Server) handleGetRelationship(w http.ResponseWriter, r *http.Request) {
	rel, err := s.relationship(r.Context(), userFrom(r.Context()).ID)
	if err != nil {
		s.log.Error("load relationship", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load relationship")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"relationship": relationshipJSON(rel)})
}

func (s *Server) handlePutRelationship(w http.ResponseWriter, r *http.Request) {
	var body relationshipPayload
	if !decodeJSON(w, r, &body) {
		return
	}

	traits := cleanList(body.Traits, 20, maxTraitText)
	dynamics := cleanList(body.Dynamics, 20, maxTraitText)
	if unknown := ai.ValidateTraitSlugs(traits); len(unknown) > 0 {
		writeError(w, http.StatusBadRequest, "unknown personality trait: "+strings.Join(unknown, ", "))
		return
	}
	if unknown := ai.ValidateDynamicSlugs(dynamics); len(unknown) > 0 {
		writeError(w, http.StatusBadRequest, "unknown relationship dynamic: "+strings.Join(unknown, ", "))
		return
	}

	customDescription := strings.TrimSpace(body.CustomDescription)
	customInstructions := strings.TrimSpace(body.CustomInstructions)
	comm := strings.TrimSpace(body.CommunicationPreferences)
	switch {
	case utf8.RuneCountInString(customDescription) > maxTextRunes:
		writeError(w, http.StatusBadRequest, "custom description is too long")
		return
	case utf8.RuneCountInString(customInstructions) > maxTextRunes:
		writeError(w, http.StatusBadRequest, "custom instructions are too long")
		return
	case utf8.RuneCountInString(comm) > maxTextRunes:
		writeError(w, http.StatusBadRequest, "communication preferences are too long")
		return
	}

	ctx := r.Context()
	userID := userFrom(ctx).ID
	rel, err := s.relationship(ctx, userID)
	if err != nil {
		s.log.Error("load relationship", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load relationship")
		return
	}

	rel.Traits = traits
	rel.Dynamics = dynamics
	rel.CommunicationPreferences = comm
	rel.CustomDescription = customDescription
	rel.CustomInstructions = customInstructions

	updated, err := s.store.UpdateRelationship(ctx, userID, rel)
	if err != nil {
		s.log.Error("save relationship", "err", err)
		writeError(w, http.StatusInternalServerError, "could not save relationship")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"relationship": relationshipJSON(updated)})
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	traits := make([]map[string]string, 0, len(ai.Traits))
	for _, t := range ai.Traits {
		traits = append(traits, map[string]string{"slug": t.Slug, "label": t.Label, "description": t.Description})
	}
	dynamics := make([]map[string]string, 0, len(ai.Dynamics))
	for _, d := range ai.Dynamics {
		dynamics = append(dynamics, map[string]string{"slug": d.Slug, "label": d.Label, "description": d.Description})
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"traits":             traits,
		"dynamics":           dynamics,
		"relationship_types": []string{"girlfriend"},
		"interaction_modes":  []string{"romantic", "casual", "playful", "supportive", "roleplay"},
	})
}

// cleanList trims entries, drops blanks and duplicates, and caps both the
// number of entries and the length of each one.
func cleanList(in []string, maxItems, maxRunes int) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, item := range in {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] || utf8.RuneCountInString(item) > maxRunes {
			continue
		}
		seen[item] = true
		out = append(out, item)
		if len(out) == maxItems {
			break
		}
	}
	return out
}

func (s *Server) setSessionCookie(w http.ResponseWriter, session auth.Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.CookieName,
		Value:    session.Token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  session.ExpiresAt,
		MaxAge:   int(time.Until(session.ExpiresAt).Seconds()),
	})
}

func (s *Server) writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidEmail),
		errors.Is(err, auth.ErrWeakPassword),
		errors.Is(err, auth.ErrPasswordTooLong):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrEmailTaken):
		writeError(w, http.StatusConflict, "that email is already registered")
	case errors.Is(err, auth.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid email or password")
	default:
		s.log.Error("auth failure", "err", err)
		writeError(w, http.StatusInternalServerError, "authentication failed")
	}
}

func userPayload(user store.User) map[string]string {
	return map[string]string{"id": user.ID.String(), "email": user.Email}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	if err := dec.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type chatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
	Mode      string `json:"mode"`
}

var validModes = map[string]bool{
	"romantic": true, "casual": true, "playful": true, "supportive": true, "roleplay": true,
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	msg := strings.TrimSpace(req.Message)
	if msg == "" {
		writeError(w, http.StatusBadRequest, "message is required")
		return
	}
	if utf8.RuneCountInString(msg) > s.cfg.MaxMessageRunes {
		writeError(w, http.StatusBadRequest, "message is too long")
		return
	}

	mode := req.Mode
	if mode == "" {
		mode = "romantic"
	}
	if !validModes[mode] {
		writeError(w, http.StatusBadRequest, "unknown interaction mode")
		return
	}

	ctx := r.Context()
	user := userFrom(ctx)

	char, err := s.store.CurrentCharacter(ctx)
	if err != nil {
		s.log.Error("load character", "err", err)
		writeError(w, http.StatusInternalServerError, "character unavailable")
		return
	}

	rel, err := s.relationship(ctx, user.ID)
	if err != nil {
		s.log.Error("load relationship", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load relationship")
		return
	}

	profile, err := s.store.Profile(ctx, user.ID)
	if err != nil {
		s.log.Error("load profile", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load profile")
		return
	}

	sessionID, err := s.resolveSession(ctx, req.SessionID, user.ID, rel.ID, char.ID, char.Version, mode)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		if errors.Is(err, errBadSessionID) {
			writeError(w, http.StatusBadRequest, "invalid session id")
			return
		}
		s.log.Error("resolve session", "err", err)
		writeError(w, http.StatusInternalServerError, "could not open session")
		return
	}

	if _, err := s.store.InsertMessage(ctx, sessionID, "user", msg, "complete"); err != nil {
		s.log.Error("insert user message", "err", err)
		writeError(w, http.StatusInternalServerError, "could not save message")
		return
	}

	// Name a brand-new conversation from its opening message. Best effort: a
	// failure here must not stop the reply.
	if err := s.store.TitleIfEmpty(ctx, sessionID, conversationTitle(msg)); err != nil {
		s.log.Warn("title conversation", "err", err, "session_id", sessionID)
	}

	history, err := s.store.RecentMessages(ctx, sessionID, s.cfg.HistoryLimit)
	if err != nil {
		s.log.Error("load history", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load history")
		return
	}

	assistantID, err := s.store.InsertMessage(ctx, sessionID, "assistant", "", "streaming")
	if err != nil {
		s.log.Error("insert assistant placeholder", "err", err)
		writeError(w, http.StatusInternalServerError, "could not start reply")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	send := func(event string, payload any) bool {
		data, err := json.Marshal(payload)
		if err != nil {
			return false
		}
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, data); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	send("meta", map[string]string{
		"session_id": sessionID.String(),
		"message_id": assistantID.String(),
	})

	aiHistory := make([]ai.HistoryMessage, 0, len(history))
	for _, m := range history {
		content := m.Content
		for _, action := range m.Actions {
			content += "\n*" + action + "*"
		}
		aiHistory = append(aiHistory, ai.HistoryMessage{Role: ai.Role(m.Role), Content: content})
	}

	aiReq := ai.Request{
		Model: s.cfg.AIModel,
		Messages: ai.BuildWithContext(ai.Character{
			Name:               char.Name,
			Description:        char.Description,
			Personality:        char.Personality,
			Background:         char.Background,
			Appearance:         char.Appearance,
			SystemInstructions: char.SystemInstructions,
			SafetyNotes:        char.SafetyNotes,
		}, ai.Context{
			Mode: mode,
			Profile: ai.Profile{
				DisplayName: profile.DisplayName,
				Description: profile.Description,
				Interests:   profile.Interests,
				Preferences: profile.Preferences,
			},
			Customization: ai.Customization{
				Traits:                   rel.Traits,
				Dynamics:                 rel.Dynamics,
				CommunicationPreferences: rel.CommunicationPreferences,
				CustomDescription:        rel.CustomDescription,
				CustomInstructions:       rel.CustomInstructions,
			},
		}, aiHistory),
		Temperature: 0.8,
		MaxTokens:   512,
	}

	var out strings.Builder
	lastPersist := time.Now()
	splitter := &ai.ActionSplitter{}
	emotion := ai.NewEmotionSplitter()

	emit := func(text string) error {
		if text == "" {
			return nil
		}
		out.WriteString(text)
		if !send("delta", map[string]string{"text": text}) {
			return context.Canceled
		}
		return nil
	}

	onDelta := func(text string) error {
		// The emotion tag is stripped first, then action lines, then whatever
		// is left is dialogue the user should see.
		if err := emit(splitter.Write(emotion.Write(text))); err != nil {
			return err
		}
		if time.Since(lastPersist) > 500*time.Millisecond {
			// Best-effort checkpoint; the final write below is authoritative.
			_ = s.store.UpdateMessage(context.Background(), assistantID, out.String(), "streaming", nil)
			lastPersist = time.Now()
		}
		return nil
	}

	genCtx, cancel := context.WithTimeout(ctx, s.cfg.AITimeout)
	defer cancel()

	usage, genErr := s.provider.Stream(genCtx, aiReq, onDelta)

	// Emit any buffered final line, such as an action with no trailing newline.
	_ = emit(splitter.Write(emotion.Flush()))
	_ = emit(splitter.Flush())

	finalStatus := "complete"
	if genErr != nil {
		switch {
		case ctx.Err() != nil:
			finalStatus = "cancelled"
		default:
			finalStatus = "failed"
		}
	}

	// Persist partial output even when the client has disconnected.
	persistCtx, persistCancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := s.store.UpdateMessage(persistCtx, assistantID, out.String(), finalStatus, actionMetadata(splitter.Actions(), emotion.Emotion())); err != nil {
		s.log.Error("persist assistant message", "err", err, "message_id", assistantID)
	}
	persistCancel()
	s.store.TouchSession(context.Background(), sessionID)

	if genErr == nil {
		send("done", map[string]any{
			"status":  finalStatus,
			"emotion": string(emotion.Emotion()),
			"usage":   map[string]int{"input_tokens": usage.InputTokens, "output_tokens": usage.OutputTokens},
		})
		return
	}

	s.log.Warn("generation failed", "err", genErr, "session_id", sessionID, "message_id", assistantID)
	send("error", map[string]string{"message": "generation failed"})
}

var errBadSessionID = errors.New("bad session id")

func (s *Server) resolveSession(ctx context.Context, raw string, userID, relationshipID, characterID uuid.UUID, version int, mode string) (uuid.UUID, error) {
	if raw == "" {
		return s.store.CreateSession(ctx, userID, relationshipID, characterID, version, mode)
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, errBadSessionID
	}
	if _, err := s.store.Session(ctx, userID, id); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// actionMetadata records the visual side of a reply: the emotion tag for the
// avatar and any roleplay actions. One JSON object so a message has a single
// metadata document rather than competing writers.
func actionMetadata(actions []string, emotion ai.Emotion) any {
	payload := map[string]any{"emotion": string(emotion)}
	if len(actions) > 0 {
		payload["actions"] = actions
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil
	}
	return string(encoded)
}

// --- Conversations ---------------------------------------------------------

type conversationJSON struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Mode      string `json:"mode"`
	Preview   string `json:"preview"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func (s *Server) handleConversations(w http.ResponseWriter, r *http.Request) {
	conversations, err := s.store.Conversations(r.Context(), userFrom(r.Context()).ID)
	if err != nil {
		s.log.Error("list conversations", "err", err)
		writeError(w, http.StatusInternalServerError, "could not load conversations")
		return
	}

	out := make([]conversationJSON, 0, len(conversations))
	for _, c := range conversations {
		title := c.Title
		if title == "" {
			title = "New conversation"
		}
		out = append(out, conversationJSON{
			ID:        c.ID.String(),
			Title:     title,
			Mode:      c.Mode,
			Preview:   strings.TrimSpace(c.Preview),
			CreatedAt: c.CreatedAt.Format(time.RFC3339),
			UpdatedAt: c.UpdatedAt.Format(time.RFC3339),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"conversations": out})
}

func (s *Server) handleRenameConversation(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid conversation id")
		return
	}

	var body struct {
		Title string `json:"title"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	title := strings.TrimSpace(body.Title)
	if title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if utf8.RuneCountInString(title) > 120 {
		writeError(w, http.StatusBadRequest, "title is too long")
		return
	}

	if err := s.store.TitleSession(r.Context(), userFrom(r.Context()).ID, id, title); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "conversation not found")
			return
		}
		s.log.Error("rename conversation", "err", err)
		writeError(w, http.StatusInternalServerError, "could not rename conversation")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"title": title})
}

func (s *Server) handleDeleteConversation(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid conversation id")
		return
	}

	if err := s.store.DeleteSession(r.Context(), userFrom(r.Context()).ID, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "conversation not found")
			return
		}
		s.log.Error("delete conversation", "err", err)
		writeError(w, http.StatusInternalServerError, "could not delete conversation")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// conversationTitle derives a list label from the first user message: first
// line, collapsed whitespace, bounded so the sidebar stays even.
func conversationTitle(message string) string {
	message = strings.TrimSpace(message)
	if i := strings.IndexByte(message, '\n'); i >= 0 {
		message = message[:i]
	}
	message = strings.Join(strings.Fields(message), " ")

	const limit = 60
	if utf8.RuneCountInString(message) > limit {
		runes := []rune(message)
		message = strings.TrimSpace(string(runes[:limit])) + "…"
	}
	if message == "" {
		return "New conversation"
	}
	return message
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
