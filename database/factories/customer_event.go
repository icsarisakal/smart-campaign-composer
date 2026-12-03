package factories

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// CustomerEvent makes a product view within the last 30 days.
var CustomerEvent = factory.New(func(fake *factory.Faker) models.CustomerEvent {
	return models.CustomerEvent{
		EventType: models.ProductView,
		Properties: db.NewJSON(map[string]any{
			"category":   fake.Pick("elektronik", "moda", "kozmetik"),
			"product_id": fake.Number(1000, 9999),
		}),
		OccurredAt: fake.Past(30 * 24 * time.Hour),
	}
}).For("customer", Customer)

// PurchaseOf makes the event a purchase of amount, the value customer metrics sum.
func PurchaseOf(amount float64, at time.Time) func(*factory.Faker, *models.CustomerEvent) {
	return func(_ *factory.Faker, e *models.CustomerEvent) {
		e.EventType = models.Purchase
		e.Properties = db.NewJSON(map[string]any{"amount": amount, "currency": "TRY"})
		e.OccurredAt = at
	}
}
