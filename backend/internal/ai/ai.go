// Package ai defines the provider-agnostic request shape and the streaming
// interface every AI provider implements.
package ai

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message is one turn sent to a provider.
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// Request is a provider-independent generation request.
type Request struct {
	Model       string
	Messages    []Message
	Temperature float64
	MaxTokens   int
}

// Usage reports token consumption when the provider supplies it.
type Usage struct {
	InputTokens  int
	OutputTokens int
}

// StreamFunc receives each incremental piece of text. Returning an error stops
// generation.
type StreamFunc func(text string) error

// Provider streams a completion. Implementations must respect ctx cancellation.
type Provider interface {
	Name() string
	Stream(ctx context.Context, req Request, onDelta StreamFunc) (Usage, error)
}

// MockProvider produces a deterministic local reply so the chat can be built and
// tested without network access or an API key.
type MockProvider struct {
	// Delay per chunk; zero means no delay.
	Delay time.Duration
}

func (MockProvider) Name() string { return "mock" }

func (m MockProvider) Stream(ctx context.Context, req Request, onDelta StreamFunc) (Usage, error) {
	reply := "This is a local mock reply. Set AI_PROVIDER=openai and AI_API_KEY to use Gemini."
	chunks := strings.Fields(reply)
	for i, chunk := range chunks {
		if err := ctx.Err(); err != nil {
			return Usage{}, err
		}
		text := chunk
		if i < len(chunks)-1 {
			text += " "
		}
		if err := onDelta(text); err != nil {
			return Usage{}, err
		}
		if m.Delay > 0 {
			select {
			case <-ctx.Done():
				return Usage{}, ctx.Err()
			case <-time.After(m.Delay):
			}
		}
	}
	return Usage{InputTokens: 0, OutputTokens: len(chunks)}, nil
}

// ErrProvider is returned when a provider responds with a non-2xx status.
var ErrProvider = errors.New("provider error")
