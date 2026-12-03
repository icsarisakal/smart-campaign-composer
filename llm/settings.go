package llm

import (
	"context"

	"app/settings"
)

const settingsKey = "llm"

// Settings choose the model for every generation and the model to retry on when it
// refuses or stays unavailable. An empty Fallback turns the retry off. The panel edits
// them, and each generation reads them, so a change applies to the next call.
type Settings struct {
	Model    Model `json:"model"`
	Fallback Model `json:"fallback"`
}

// DefaultSettings apply until the panel saves a choice. LLM_MODEL and
// LLM_FALLBACK_MODEL override them per environment (development uses Sonnet).
var DefaultSettings = Settings{Model: Opus, Fallback: Sonnet}

// Service is what the application holds: the client and the defaults of this
// environment.
type Service struct {
	Client   Client
	Defaults Settings
}

// Mocked reports whether calls go to the built-in mock instead of Claude, so the
// interface can say so.
func (s *Service) Mocked() bool {
	_, ok := s.Client.(*Mock)
	return ok
}

func (s *Service) Settings(ctx context.Context) (Settings, error) {
	return LoadSettings(ctx, s.Defaults)
}

// ParseModel returns the model named by id, if it is one of Models.
func ParseModel(id string) (Model, bool) {
	for _, m := range Models {
		if string(m) == id {
			return m, true
		}
	}

	return "", false
}

func LoadSettings(ctx context.Context, defaults Settings) (Settings, error) {
	return settings.Load(ctx, settingsKey, defaults)
}

func SaveSettings(ctx context.Context, s Settings) error {
	if s.Fallback == s.Model {
		s.Fallback = ""
	}

	return settings.Save(ctx, settingsKey, s)
}
