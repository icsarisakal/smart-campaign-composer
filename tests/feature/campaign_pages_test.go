package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/workflow"
	"go.laravel.com/workflowtest"

	"app/campaigns"
	"app/insights"
	"app/models"
	"app/planning"
	"app/tests"
	"app/workflows"
)

func TestCreatingACampaignStartsItsWorkflow(t *testing.T) {
	client := tests.SignedIn(t)
	started := workflowtest.New(client)

	client.Post("/campaigns", url.Values{"brief": {"Ankara'daki müşterilere kış indirimi SMS'i"}})

	c, err := model.Query[models.Campaign]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	started.AssertStarted(func(w workflows.CampaignLifecycle) bool { return w.CampaignID == c.ID })
	if c.Stage != models.StageGenerating || c.WorkflowRunID == nil {
		t.Errorf("campaign = stage %s, run %v", c.Stage, c.WorkflowRunID)
	}
}

func TestABriefIsRequired(t *testing.T) {
	client := tests.SignedIn(t)

	client.Post("/campaigns", url.Values{"brief": {"kısa"}}).AssertInvalid("brief")
}

func TestTheReviewScreenShowsEveryPart(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)

	client.Get(fmt.Sprintf("/campaigns/%d", c.ID)).
		AssertOK().
		AssertInertia("Campaigns/Show").
		AssertProp("campaign.stage", "review").
		AssertProp("plan.name", "Kış indirimi").
		AssertProp("parts", []string{"sms"}).
		AssertProp("contents.0.part", "sms").
		AssertProp("contents.0.sms.info.parts", 1).
		AssertProp("segment.preview.reachable_sms", 1).
		AssertProp("polling", false)
}

func TestTheReviewScreenCountsASendingCampaignsMessages(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	smsCustomer(client, "Ankara", false)
	c, messages := queuedCampaign(t, client, []models.Channel{models.SMS})
	client.Attempt(chunkOf(c, messages[:1])).AssertSucceeded()

	client.Get(fmt.Sprintf("/campaigns/%d", c.ID)).
		AssertOK().
		AssertProp("campaign.stage", "sending").
		AssertProp("delivery.0.channel", "sms").
		AssertProp("delivery.0.total", 2).
		AssertProp("delivery.0.queued", 1).
		AssertProp("delivery.0.sent", 1).
		AssertProp("polling", true)
}

func TestPartsAreApprovedOneByOne(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)

	client.Post(fmt.Sprintf("/campaigns/%d/approvals", c.ID), url.Values{"part": {"plan"}, "decision": {"approved"}}).
		AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	client.AssertDatabaseHas("campaigns", db.Values{"id": c.ID, "plan_approval": "approved", "segment_approval": "pending"})
}

func TestScheduleIsRefusedUntilEveryPartIsApproved(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)

	client.Post(fmt.Sprintf("/campaigns/%d/schedule", c.ID), url.Values{"when": {"now"}}).AssertInvalid("schedule")
}

func TestApprovingSchedulesThroughTheWorkflow(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)
	approveParts(t, client, c.ID, campaigns.PartPlan, campaigns.PartSegment, campaigns.PartSMS)
	later := client.Now().Add(48 * time.Hour).In(istanbul(t)).Format("2006-01-02T15:04")

	client.Post(fmt.Sprintf("/campaigns/%d/schedule", c.ID), url.Values{"when": {"later"}, "scheduled_at": {later}}).
		AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	got := campaign(t, client, c.ID)
	if got.Status != models.Scheduled || got.ScheduledAt == nil || got.ScheduledAt.Sub(client.Now()) < 47*time.Hour {
		t.Errorf("campaign = %s at %v", got.Status, got.ScheduledAt)
	}

	client.Put(fmt.Sprintf("/campaigns/%d/contents/%d", c.ID, smsContent(t, client, c.ID).ID), url.Values{"body_text": {"Yeni metin"}}).
		AssertFlash("error", "Kampanya planlandı ya da bitti; değiştirmek için önce taslağa geri alın.")

	client.Delete(fmt.Sprintf("/campaigns/%d/schedule", c.ID)).AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))
	if got := campaign(t, client, c.ID); got.Status != models.Draft || got.PlanApproval != models.Pending {
		t.Errorf("after revert campaign = %s, plan %s", got.Status, got.PlanApproval)
	}
}

func TestRevertIsRefusedOnTheScreenOnceSendingStarted(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)
	scheduleIn(t, client, run, c.ID, time.Hour)
	got := campaign(t, client, c.ID)
	if err := model.Update(client.Context(), &got, db.Values{"sending_started_at": client.Now()}); err != nil {
		t.Fatal(err)
	}

	client.Delete(fmt.Sprintf("/campaigns/%d/schedule", c.ID)).
		AssertFlash("error", "Gönderim başladı; kampanya taslağa alınamaz, yalnızca iptal edilebilir.")
}

func TestRegeneratingAPartGoesThroughTheWorkflow(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)
	fakeLLM(client).ReplyFor("content.sms", map[string]string{"body_text": "Kış geldi, %20 indirim seni bekliyor."})

	client.Post(fmt.Sprintf("/campaigns/%d/regenerations", c.ID), url.Values{"part": {"sms"}, "feedback": {"Daha sıcak bir dil"}}).
		AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	content := smsContent(t, client, c.ID)
	if content.Version != 2 || *content.BodyText != "Kış geldi, %20 indirim seni bekliyor." {
		t.Errorf("sms = v%d %q", content.Version, *content.BodyText)
	}
	if got := campaign(t, client, c.ID); got.Stage != models.StageReview {
		t.Errorf("stage = %s, want review", got.Stage)
	}
}

func TestEditingTheSMSChecksItsSize(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)
	path := fmt.Sprintf("/campaigns/%d/contents/%d", c.ID, smsContent(t, client, c.ID).ID)

	client.Put(path, url.Values{"body_text": {"Kış " + strings.Repeat("indirimi ", 30)}}).AssertInvalid("content")
	client.Put(path, url.Values{"body_text": {"Kışa özel %20 indirim, kod KIS20."}}).AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	if content := smsContent(t, client, c.ID); content.Version != 2 || content.Approval != models.Pending {
		t.Errorf("sms = v%d %s", content.Version, content.Approval)
	}
}

func TestEditingThePlanMarksTheRestStale(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)

	client.PutJSON(fmt.Sprintf("/campaigns/%d/plan", c.ID), map[string]any{
		"name": "Kış indirimi", "objective": "Satış", "channels": []string{"sms"},
		"audience_description": "İzmir'deki müşteriler", "key_message": "Kışa %20", "tone": "samimi",
		"language": "tr", "constraints": []string{},
	}).AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	got := campaign(t, client, c.ID)
	plan, _ := campaigns.PlanOf(got)
	if plan.AudienceDescription != "İzmir'deki müşteriler" || !got.SegmentStale || got.PlanVersion != 2 {
		t.Errorf("campaign = plan %+v, segment stale %v, version %d", plan, got.SegmentStale, got.PlanVersion)
	}
}

func TestAnsweringQuestionsResumesTheWorkflow(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	fake := fakeLLM(client)
	fake.ReplyFor("plan", planning.Result{Status: planning.NeedsClarification, Questions: []planning.Question{
		{ID: "channel", Question: "Hangi kanal?", Reason: "Belli değil"},
	}})
	fake.ReplyFor("plan", readyPlanResult([]models.Channel{models.SMS}, false))
	scriptParts(fake, []models.Channel{models.SMS})
	c := newCampaign(t, client)
	workflowtest.Start(client, workflows.CampaignLifecycle{CampaignID: c.ID})

	client.Get(fmt.Sprintf("/campaigns/%d", c.ID)).AssertProp("questions.questions.0.id", "channel")
	client.PostJSON(fmt.Sprintf("/campaigns/%d/answers", c.ID), map[string]any{
		"answers": []map[string]string{{"question_id": "channel", "question": "Hangi kanal?", "answer": "SMS"}},
	}).AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	if got := campaign(t, client, c.ID); got.Stage != models.StageReview {
		t.Errorf("stage = %s, want review", got.Stage)
	}
}

func TestCancellingStopsTheCampaignAndItsRun(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)
	got := campaign(t, client, c.ID)
	if err := model.Update(client.Context(), &got, db.Values{"workflow_run_id": string(run.ID())}); err != nil {
		t.Fatal(err)
	}

	client.Post(fmt.Sprintf("/campaigns/%d/cancellation", c.ID), nil).AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	if info, _, _ := workflow.Find(client.Context(), run.ID()); info.Status != workflow.Cancelled {
		t.Errorf("run status = %s, want cancelled", info.Status)
	}
	if got := campaign(t, client, c.ID); got.Status != models.Cancelled || got.Stage != models.StageCancelled {
		t.Errorf("campaign = %s / %s", got.Status, got.Stage)
	}
}

func smsContent(t *testing.T, client interface{ Context() context.Context }, campaignID int64) models.CampaignContent {
	t.Helper()
	c, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", campaignID).WhereEq("channel", models.SMS).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func istanbul(t *testing.T) *time.Location {
	t.Helper()
	location, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		t.Fatal(err)
	}

	return location
}

func TestAskingForASummaryResumesTheWaitingRun(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := sentRun(t, client)
	queued := queuetest.New(client)

	client.Post(fmt.Sprintf("/campaigns/%d/summaries", c.ID), nil).AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	queued.AssertNotPushed[insights.SummarizeCampaign]()
	if got := campaign(t, client, c.ID); got.Stage != models.StageSummarizing {
		t.Errorf("stage = %s, want summarizing", got.Stage)
	}
}

func TestAskingForAnotherSummaryQueuesAJob(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := sentRun(t, client)
	fakeLLM(client).ReplyFor("summary", summaryReply())
	run.Resume(workflows.SummarizeFor(c.ID), true).AssertCompleted()
	queued := queuetest.New(client)

	client.Post(fmt.Sprintf("/campaigns/%d/summaries", c.ID), nil).AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	queued.AssertPushed(func(job queuetest.Job[insights.SummarizeCampaign]) bool { return job.Job.CampaignID == c.ID })
}

func TestADraftCannotBeSummarised(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)

	client.From(fmt.Sprintf("/campaigns/%d", c.ID)).Post(fmt.Sprintf("/campaigns/%d/summaries", c.ID), nil).
		AssertRedirect(fmt.Sprintf("/campaigns/%d", c.ID))

	client.AssertDatabaseMissing("campaigns", db.Values{"id": c.ID, "stage": "summarizing"})
}

func TestTheReviewScreenShowsASentCampaignsResultsAndSummary(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := sentRun(t, client)
	fakeLLM(client).ReplyFor("summary", summaryReply())
	run.Resume(workflows.SummarizeFor(c.ID), true).AssertCompleted()

	client.Get(fmt.Sprintf("/campaigns/%d", c.ID)).
		AssertOK().
		AssertProp("campaign.stage", "sent").
		AssertProp("results.report.total.sent", 1).
		AssertProp("results.report.channels.0.channel", "sms").
		AssertProp("results.insights.0.summary", summaryReply().Summary).
		AssertProp("results.insights.0.recommendations.0.area", "audience").
		AssertProp("polling", false)
}

func TestTheReviewScreenShowsTheCampaignsTimeline(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)
	approveParts(t, client, c.ID, campaigns.PartPlan)

	client.Get(fmt.Sprintf("/campaigns/%d", c.ID)).
		AssertOK().
		AssertProp("timeline.0.type", "approval.changed").
		AssertProp("timeline.0.actor", "user")
}

func TestTheAuditPageFiltersByEntityAndActor(t *testing.T) {
	client := tests.SignedIn(t)
	c, _ := reviewedCampaign(t, client)
	approveParts(t, client, c.ID, campaigns.PartPlan)

	client.Get(fmt.Sprintf("/audit?entity=campaign&entity_id=%d&actor=user", c.ID)).
		AssertOK().
		AssertInertia("Audit/Index").
		AssertProp("entries.0.action", "approval.changed").
		AssertProp("entries.0.entity_id", c.ID).
		AssertProp("more", false)
	client.Get("/audit?actor=ai").AssertOK().AssertProp("entries.0.actor", "ai")
}
