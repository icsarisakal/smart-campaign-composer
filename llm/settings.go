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

var DefaultSettings = Settings{Model: Opus, Fallback: Sonnet}

func LoadSettings(ctx context.Context) (Settings, error) {
	setting, err := model.Find[models.Setting](ctx, settingsKey)
	var notFound *db.NotFoundError
	if errors.As(err, &notFound) {
		return DefaultSettings, nil
	}
	if err != nil {
		return Settings{}, err
	}

	settings := DefaultSettings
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
