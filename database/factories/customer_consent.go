package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// CustomerConsent makes an İYS-sourced SMS opt-in.
var CustomerConsent = factory.New(func(fake *factory.Faker) models.CustomerConsent {
	return models.CustomerConsent{
		Channel: models.SMS,
		Status:  models.OptIn,
		Source:  models.FromIYS,
		IYSRef:  new("IYS-" + fake.Alphanumeric(12)),
	}
}).For("customer", Customer)

func ConsentFor(channel models.Channel, status models.ConsentStatus) func(*factory.Faker, *models.CustomerConsent) {
	return func(_ *factory.Faker, c *models.CustomerConsent) {
		c.Channel = channel
		c.Status = status
	}
}
