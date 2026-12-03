package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/activity"
	"app/brand"
	"app/campaigns"
	"app/models"
	"app/tests"
)

func lastAudit(t *testing.T, client *laraveltest.Client, entityType, action string) models.AuditLog {
	t.Helper()
	entry, err := model.Query[models.AuditLog]().WhereEq("entity_type", entityType).WhereEq("action", action).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatalf("no %s %s audit entry: %v", entityType, action, err)
	}

	return entry
}

func TestReviewingACampaignIsAuditedWithItsActor(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)

	if err := campaigns.SetApproval(client.Context(), c.ID, campaigns.PartPlan, models.Approved); err != nil {
		t.Fatal(err)
	}

	generated := lastAudit(t, client, "campaign", "plan.generated")
	if generated.EntityID != c.ID || generated.Actor != models.ByAI || generated.Diff.V["plan_version"] != float64(1) {
		t.Errorf("plan.generated = %+v", generated)
	}
	approval := lastAudit(t, client, "campaign", "approval.changed")
	change, _ := approval.Diff.V["approval"].(map[string]any)
	if approval.Actor != models.ByUser || approval.Diff.V["part"] != "plan" || change["old"] != "pending" || change["new"] != "approved" {
		t.Errorf("approval.changed = %+v", approval)
	}
	client.AssertDatabaseHas("activity_logs", db.Values{"campaign_id": c.ID, "type": "approval.changed", "actor": "user", "message": "Plan: onaylandı."})
}

func TestAnEditKeepsTheOldAndNewContent(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)

	if problems, err := campaigns.UpdateSMS(client.Context(), c.ID, "Kışa özel %20 indirim, kod KIS20."); err != nil || len(problems) > 0 {
		t.Fatalf("UpdateSMS = %v, %v", problems, err)
	}

	edited := lastAudit(t, client, "campaign", "content.edited")
	change, _ := edited.Diff.V["content"].(map[string]any)
	if edited.Actor != models.ByUser || change["old"] != "Kışa %20 indirim, kod KIS20." || change["new"] != "Kışa özel %20 indirim, kod KIS20." {
		t.Errorf("content.edited = %+v", edited)
	}
}

func TestSendingAndItsEndAreOnTheTimeline(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := sentRun(t, client)
	// The run's steps buffer their lines, as a worker's would.
	if err := client.Tick("activity.flush"); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("activity_logs", db.Values{"campaign_id": c.ID, "type": "sending.started", "message": "Gönderim başladı: 1 mesaj."})
	client.AssertDatabaseHas("activity_logs", db.Values{"campaign_id": c.ID, "type": "sent", "actor": "system"})
	lastAudit(t, client, "campaign", "sent")
}

func TestChangingASettingIsAudited(t *testing.T) {
	client := tests.SignedIn(t)
	settings := brand.Defaults
	settings.Name = "Yeni Mağaza"

	if err := brand.Save(client.Context(), settings); err != nil {
		t.Fatal(err)
	}

	entry := lastAudit(t, client, "settings", "brand.changed")
	change, _ := entry.Diff.V["brand"].(map[string]any)
	if entry.Actor != models.ByUser || change["old"] != nil || change["new"].(map[string]any)["name"] != "Yeni Mağaza" {
		t.Errorf("brand.changed = %+v", entry)
	}
}

func TestAnUnsubscribeIsAuditedWithoutTheAddress(t *testing.T) {
	client := tests.SignedIn(t)
	m := sentMessage(client, models.Email)

	postEvent(t, client, models.Email, eventFor(m, models.EventUnsubscribed, nil), webhookSecret).AssertOK()

	entry := lastAudit(t, client, "customer", "consent.withdrawn")
	if entry.EntityID != m.CustomerID || entry.Actor != models.BySystem || entry.Diff.V["message_id"] != float64(m.ID) {
		t.Errorf("consent.withdrawn = %+v", entry)
	}
}

func TestBufferedActivityIsWrittenByTheTick(t *testing.T) {
	client := tests.SignedIn(t)
	c := newCampaign(t, client)
	activity.From(client.Context()).Add(activity.Entry{
		CampaignID: c.ID, Type: "note", Message: "Arabellekten", Actor: models.BySystem, At: client.Now(),
	})
	client.AssertDatabaseMissing("activity_logs", db.Values{"message": "Arabellekten"})

	if err := client.Tick("activity.flush"); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("activity_logs", db.Values{"campaign_id": c.ID, "message": "Arabellekten"})
}

func TestActivityPartitionsAreCreatedAhead(t *testing.T) {
	client := tests.SignedIn(t)
	client.Travel(62 * 24 * time.Hour)

	client.Attempt(activity.CreatePartitions{}).AssertSucceeded()

	ahead := client.Now().UTC().AddDate(0, 3, 0).Format("2006_01")
	exists, err := db.SelectOne[bool](client.Context(), "select to_regclass(?) is not null", "activity_logs_"+ahead)
	if err != nil || !exists {
		t.Errorf("partition activity_logs_%s exists = %v, %v", ahead, exists, err)
	}
}
