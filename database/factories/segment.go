package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// Segment makes a named segment; give it a definition with an override.
var Segment = factory.New(func(fake *factory.Faker) models.Segment {
	return models.Segment{Name: fake.Sentence(), Definition: db.NewJSON(map[string]any{})}
})
