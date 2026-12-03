package feature_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/insights"
	"app/models"
	"app/tests"
)

func summaryReply() insights.Output {
	return insights.Output{
		Summary:    "Kampanya hedefine yaklaştı; SMS'te tıklama oranı %50,0 oldu.",
		Highlights: []string{"SMS'lerin %66,7'si iletildi.", "1 dönüşüm, 120,50 TL gelir."},
		Recommendations: []models.Recommendation{
			{Title: "Kitleyi genişletin", Detail: "Ankara dışındaki şehirleri de deneyin; kitle 3 kişiydi.", Area: "audience"},
			{Title: "Gönderim saatini test edin", Detail: "Akşam saatlerinde gönderip tıklama oranını karşılaştırın.", Area: "timing"},
		},
	}
}

func markSent(t *testing.T, client *laraveltest.Client, id int64) {
	t.Helper()
	if _, err := db.Table("campaigns").WhereEq("id", id).
		Update(client.Context(), db.Values{"status": models.Sent, "stage": models.StageSent, "sent_at": client.Now()}); err != nil {
		t.Fatal(err)
	}
}

func TestASummaryIsWrittenFromTheCampaignsResults(t *testing.T) {
	client := tests.SignedIn(t)
	for range 3 {
		smsCustomer(client, "Ankara", false)
	}
	c, messages := sentCampaign(t, client, []models.Channel{models.SMS}, false)
	markSent(t, client, c.ID)
	report(t, client, messages[0], map[string]any{"amount": 120.5}, models.EventDelivered, models.EventClicked, models.EventConverted)
	report(t, client, messages[1], nil, models.EventDelivered)
	fake := fakeLLM(client)
	fake.ReplyFor("summary", summaryReply())

	insight, err := insights.Summarize(client.Context(), c.ID, models.FromUser)
	if err != nil {
		t.Fatal(err)
	}

	if insight.Summary != summaryReply().Summary || len(insight.Recommendations.V) != 2 || insight.Source != models.FromUser {
		t.Errorf("insight = %+v", insight)
	}
	request := fake.Requests[len(fake.Requests)-1].Messages[0].Text
	if !strings.Contains(request, `"converted": 1`) || !strings.Contains(request, `"revenue": 120.5`) || !strings.Contains(request, `"over": false`) {
		t.Errorf("the request does not carry the results:\n%s", request)
	}
	var metrics map[string]any
	if err := json.Unmarshal(insight.Metrics.V, &metrics); err != nil || metrics["results"] == nil {
		t.Errorf("metrics = %s, %v", insight.Metrics.V, err)
	}
	client.AssertDatabaseHas("ai_generations", db.Values{"campaign_id": c.ID, "step": "summary", "status": "succeeded"})
	if got := campaign(t, client, c.ID); got.Stage != models.StageSent || got.LastError != nil {
		t.Errorf("campaign = stage %s, error %v", got.Stage, got.LastError)
	}
}

func TestASummaryComparesWithEarlierCampaigns(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	earlier, earlierMessages := sentCampaign(t, client, []models.Channel{models.SMS}, false)
	markSent(t, client, earlier.ID)
	report(t, client, earlierMessages[0], nil, models.EventDelivered)
	client.Travel(8 * 24 * time.Hour)
	c, _ := sentCampaign(t, client, []models.Channel{models.SMS}, false)
	markSent(t, client, c.ID)
	fake := fakeLLM(client)
	fake.ReplyFor("summary", summaryReply())

	if _, err := insights.Summarize(client.Context(), c.ID, models.FromWindow); err != nil {
		t.Fatal(err)
	}

	request := fake.Requests[len(fake.Requests)-1].Messages[0].Text
	if !strings.Contains(request, `"benchmark": {`) || !strings.Contains(request, `"campaigns": 1`) {
		t.Errorf("the request has no benchmark:\n%s", request)
	}
}

func TestACampaignThatReachedNoOneIsSummarisedWithoutClaude(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	c, _ := scheduledCampaign(t, client, []models.Channel{models.SMS}, false)
	markSent(t, client, c.ID)
	calls := len(fakeLLM(client).Requests)

	insight, err := insights.Summarize(client.Context(), c.ID, models.FromWindow)

	if err != nil || !strings.Contains(insight.Summary, "ulaşan mesaj olmadı") || len(fakeLLM(client).Requests) != calls {
		t.Errorf("insight = %+v, %v", insight, err)
	}
}

func TestASummaryOutsideTheLimitsIsSentBackToClaude(t *testing.T) {
	problems := insights.Validate(insights.Output{Summary: strings.Repeat("a", 901), Highlights: []string{"tek"}})

	if len(problems) != 3 {
		t.Errorf("problems = %v, want summary length, highlight and recommendation counts", problems)
	}
}

func TestOnlyASentCampaignIsSummarised(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	c, _ := scheduledCampaign(t, client, []models.Channel{models.SMS}, false)

	if _, err := insights.Summarize(client.Context(), c.ID, models.FromUser); err != insights.ErrNotSent {
		t.Errorf("err = %v, want ErrNotSent", err)
	}
	if n, _ := model.Query[models.CampaignInsight]().Count(client.Context()); n != 0 {
		t.Errorf("%d insights written", n)
	}
}
