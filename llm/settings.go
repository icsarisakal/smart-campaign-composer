package llm

import (
	"context"
	"encoding/json"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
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
	setting, err := model.Find[models.Setting](ctx, settingsKey)
	var notFound *db.NotFoundError
	if errors.As(err, &notFound) {
		return defaults, nil
	}
	if err != nil {
		return Settings{}, err
	}

	settings := defaults
	if err := json.Unmarshal(setting.Value.V, &settings); err != nil {
		return Settings{}, err
	}

	return settings, nil
}

func SaveSettings(ctx context.Context, settings Settings) error {
	if settings.Fallback == settings.Model {
		settings.Fallback = ""
	}

	value, err := json.Marshal(settings)
	if err != nil {
		return err
	}

	_, err = model.Upsert(ctx, []models.Setting{{ID: settingsKey, Value: db.NewJSON(json.RawMessage(value))}}, []string{"key"}, "value")

	return err
}
