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
	"mykonjo/backend/internal/config"
	"mykonjo/backend/internal/store"
)

type Server struct {
	cfg      config.Config
	store    *store.Store
	provider ai.Provider
	log      *slog.Logger
}

func New(cfg config.Config, st *store.Store, provider ai.Provider, log *slog.Logger) *Server {
	return &Server{cfg: cfg, store: st, provider: provider, log: log}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(cors)

	r.Get("/healthz", s.handleHealth)
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/chat", s.handleChat)
		r.Get("/sessions/{id}/messages", s.handleSessionMessages)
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
	session, err := s.store.Session(ctx, id)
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
	}

	out := make([]messageJSON, 0, len(messages))
	for _, m := range messages {
		out = append(out, messageJSON{ID: m.ID.String(), Role: m.Role, Content: m.Content})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"session_id": id.String(),
		"mode":       session.Mode,
		"messages":   out,
	})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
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

	char, err := s.store.CurrentCharacter(ctx)
	if err != nil {
		s.log.Error("load character", "err", err)
		writeError(w, http.StatusInternalServerError, "character unavailable")
		return
	}

	sessionID, err := s.resolveSession(ctx, req.SessionID, char.ID, char.Version, mode)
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
		Messages: ai.Build(ai.Character{
			Name:               char.Name,
			Description:        char.Description,
			Personality:        char.Personality,
			Background:         char.Background,
			Appearance:         char.Appearance,
			SystemInstructions: char.SystemInstructions,
			SafetyNotes:        char.SafetyNotes,
		}, mode, aiHistory),
		Temperature: 0.8,
		MaxTokens:   512,
	}

	var out strings.Builder
	lastPersist := time.Now()
	splitter := &ai.ActionSplitter{}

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
		// Action lines are stored but never sent to the chat UI.
		if err := emit(splitter.Write(text)); err != nil {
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
	if err := s.store.UpdateMessage(persistCtx, assistantID, out.String(), finalStatus, actionMetadata(splitter.Actions())); err != nil {
		s.log.Error("persist assistant message", "err", err, "message_id", assistantID)
	}
	persistCancel()
	s.store.TouchSession(context.Background(), sessionID)

	if genErr == nil {
		send("done", map[string]any{
			"status": finalStatus,
			"usage":  map[string]int{"input_tokens": usage.InputTokens, "output_tokens": usage.OutputTokens},
		})
		return
	}

	s.log.Warn("generation failed", "err", genErr, "session_id", sessionID, "message_id", assistantID)
	send("error", map[string]string{"message": "generation failed"})
}

var errBadSessionID = errors.New("bad session id")

func (s *Server) resolveSession(ctx context.Context, raw string, characterID uuid.UUID, version int, mode string) (uuid.UUID, error) {
	if raw == "" {
		return s.store.CreateSession(ctx, characterID, version, mode)
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, errBadSessionID
	}
	if _, err := s.store.Session(ctx, id); err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func actionMetadata(actions []string) any {
	if len(actions) == 0 {
		return nil
	}
	payload, err := json.Marshal(map[string]any{"actions": actions})
	if err != nil {
		return nil
	}
	return string(payload)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
