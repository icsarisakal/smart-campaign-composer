package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Campaign = factory.New(func(fake *factory.Faker) models.Campaign {
	return models.Campaign{
		Name:     fake.Sentence(),
		Brief:    fake.Paragraph(),
		Channels: db.NewJSON([]models.Channel{models.SMS}),
	}
})

var CampaignContent = factory.New(func(fake *factory.Faker) models.CampaignContent {
	return models.CampaignContent{
		Channel:  models.SMS,
		BodyText: new(fake.Sentence()),
	}
}).For("campaign", Campaign)
