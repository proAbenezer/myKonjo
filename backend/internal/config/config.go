package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime configuration. Values come from the environment so
// the same binary runs locally and in production.
type Config struct {
	Addr            string
	DatabaseURL     string
	AIProvider      string
	AIBaseURL       string
	AIAPIKey        string
	AIModel         string
	AITimeout       time.Duration
	MaxMessageRunes int
	HistoryLimit    int
	AutoMigrate     bool
	SessionTTL      time.Duration
	CookieName      string
	CookieSecure    bool
	CORSOrigins     []string
}

func Load() (Config, error) {
	// Development convenience: pick up .env when present. Real environment
	// variables always win, and production simply has no .env file.
	loadDotEnv(".env")

	c := Config{
		Addr:            env("APP_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		AIProvider:      env("AI_PROVIDER", "mock"),
		AIBaseURL:       env("AI_BASE_URL", "https://generativelanguage.googleapis.com/v1beta/openai"),
		AIAPIKey:        os.Getenv("AI_API_KEY"),
		AIModel:         os.Getenv("AI_MODEL"),
		AITimeout:       envDuration("AI_TIMEOUT", 90*time.Second),
		MaxMessageRunes: envInt("MAX_MESSAGE_RUNES", 4000),
		HistoryLimit:    envInt("HISTORY_LIMIT", 40),
		AutoMigrate:     envBool("AUTO_MIGRATE", true),
		SessionTTL:      envDuration("SESSION_TTL", 720*time.Hour),
		CookieName:      env("COOKIE_NAME", "mykonjo_session"),
		CookieSecure:    envBool("COOKIE_SECURE", false),
		CORSOrigins:     envList("CORS_ORIGINS", []string{"http://localhost:5173", "http://127.0.0.1:5173"}),
	}

	if c.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if c.AIProvider != "mock" {
		if c.AIAPIKey == "" {
			return Config{}, errors.New("AI_API_KEY is required unless AI_PROVIDER=mock")
		}
		if c.AIModel == "" {
			return Config{}, errors.New("AI_MODEL is required unless AI_PROVIDER=mock")
		}
	}
	return c, nil
}

// loadDotEnv reads KEY=VALUE pairs from path and sets any that are not already
// present in the environment. A missing file is ignored.
func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

// envList reads a comma-separated list, trimming blanks. An unset or empty
// value returns the fallback.
func envList(key string, fallback []string) []string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	out := make([]string, 0, 4)
	for _, item := range strings.Split(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}
