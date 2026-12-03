package factories

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

// Message makes a sent SMS. To put several messages on one campaign, Recycle the
// campaign and one of its contents.
var Message = factory.New(func(fake *factory.Faker) models.Message {
	return models.Message{
		Channel:        models.SMS,
		ToAddress:      "+905000000000",
		Status:         models.MessageSent,
		IdempotencyKey: fake.UUID(),
		SentAt:         new(fake.Past(24 * time.Hour)),
	}
}).For("campaign", Campaign).For("content", CampaignContent).For("customer", Customer)

func MessageStatusOf(status models.MessageStatus) func(*factory.Faker, *models.Message) {
	return func(_ *factory.Faker, m *models.Message) {
		m.Status = status
	}
}

var MessageEvent = factory.New(func(fake *factory.Faker) models.MessageEvent {
	return models.MessageEvent{
		Type:       models.EventDelivered,
		Payload:    db.NewJSON(map[string]any{}),
		OccurredAt: fake.Past(time.Hour),
	}
}).For("message", Message)

func MessageEventOf(t models.MessageEventType) func(*factory.Faker, *models.MessageEvent) {
	return func(_ *factory.Faker, e *models.MessageEvent) {
		e.Type = t
	}
}
