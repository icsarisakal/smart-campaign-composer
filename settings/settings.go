// Package settings stores application settings that the panel changes at runtime, one
// JSON value per key in the settings table.
package settings

import (
	"context"
	"encoding/json"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Load reads key into a copy of defaults, so fields the stored value lacks keep
// their default. A key that was never saved returns defaults.
func Load[T any](ctx context.Context, key string, defaults T) (T, error) {
	setting, err := model.Find[models.Setting](ctx, key)
	var notFound *db.NotFoundError
	if errors.As(err, &notFound) {
		return defaults, nil
	}
	if err != nil {
		return defaults, err
	}

	value := defaults
	if err := json.Unmarshal(setting.Value.V, &value); err != nil {
		return defaults, err
	}

	return value, nil
}

func Save[T any](ctx context.Context, key string, value T) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}

	_, err = model.Upsert(ctx, []models.Setting{{ID: key, Value: db.NewJSON(json.RawMessage(encoded))}}, []string{"key"}, "value")

	return err
}
