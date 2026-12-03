package feature_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheLoadTestSendsACampaignPreparedWithoutClaude(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", true)
	smsCustomer(client, "Ankara", true)
	smsCustomer(client, "İzmir", true)
	export := filepath.Join(t.TempDir(), "ids.json")

	client.Command("campaign:load-test --channels=sms,email --cities=Ankara --ab --export=" + export).AssertSuccessful()

	c, err := model.Query[models.Campaign]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if c.Status != models.Sent || !c.ABTest {
		t.Errorf("campaign = %s, A/B %v", c.Status, c.ABTest)
	}
	client.AssertDatabaseCount("messages", 4)
	client.AssertDatabaseMissing("messages", db.Values{"campaign_id": c.ID, "status": "queued"})
	if n := len(fakeLLM(client).Requests); n != 0 {
		t.Errorf("the load test called Claude %d times", n)
	}

	raw, err := os.ReadFile(export)
	if err != nil {
		t.Fatal(err)
	}
	var ids []map[string]string
	if err := json.Unmarshal(raw, &ids); err != nil || len(ids) != 4 || ids[0]["id"] == "" {
		t.Errorf("exported %s, %v", raw, err)
	}
}
