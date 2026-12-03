package feature_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/campaigns"
	"app/insights"
	"app/llm"
	"app/models"
	"app/planning"
	"app/segment"
	"app/sending"
	"app/services"
	"app/tests"
	"app/workflows"
)

func readyPlanResult(channels []models.Channel, abTest bool) planning.Result {
	return planning.Result{Status: planning.Ready, Questions: []planning.Question{}, Plan: &planning.Plan{
		Name: "Kış indirimi", Objective: "Satış", Channels: channels, AudienceDescription: "Ankara'daki müşteriler",
		KeyMessage: "Kışa %20 indirim", Tone: "samimi", ABTest: abTest, Language: "tr", Constraints: []string{},
	}}
}

func fakeLLM(client *laraveltest.Client) *llm.Fake {
	return services.From(client.Context()).LLM.Client.(*llm.Fake)
}

// scriptParts queues Claude's replies for a campaign's segment and content.
func scriptParts(fake *llm.Fake, channels []models.Channel) {
	fake.ReplyFor("segment", segmentOf(segment.All, []segment.Condition{cityIn(`["Ankara"]`)}, nil, channels...))
	fake.ReplyFor("content.sms", map[string]string{"body_text": "Kışa %20 indirim, kod KIS20."})
	fake.ReplyFor("content.email", emailBlocks("Kış indirimi başladı"))
	fake.ReplyFor("content.email", emailBlocks("Son günler: KIS20"))
}

func newCampaign(t *testing.T, client *laraveltest.Client) models.Campaign {
	t.Helper()
	c, err := campaigns.Create(client.Context(), "Ankara'ya kış indirimi")
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func campaign(t *testing.T, client *laraveltest.Client, id int64) models.Campaign {
	t.Helper()
	c, err := model.Find[models.Campaign](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return c
}

// reviewedCampaign runs a single-channel SMS campaign to review.
func reviewedCampaign(t *testing.T, client *laraveltest.Client) (models.Campaign, *workflowtest.Run) {
	t.Helper()
	smsCustomer(client, "Ankara", false)
	fake := fakeLLM(client)
	fake.ReplyFor("plan", readyPlanResult([]models.Channel{models.SMS}, false))
	scriptParts(fake, []models.Channel{models.SMS})
	c := newCampaign(t, client)

	run := startLifecycle(client, c.ID)
	run.AssertWaitingFor(workflows.CommandsFor(c.ID))

	return c, run
}

// startLifecycle starts a campaign's run claiming its tokens, as the handler does.
func startLifecycle(client *laraveltest.Client, id int64) *workflowtest.Run {
	return workflowtest.Start(client, workflows.CampaignLifecycle{CampaignID: id},
		workflowtest.ClaimToken(workflows.CommandsFor(id)), workflowtest.ClaimToken(sending.SentFor(id)),
		workflowtest.ClaimToken(workflows.SummarizeFor(id)))
}

func approveParts(t *testing.T, client *laraveltest.Client, id int64, parts ...campaigns.Part) {
	t.Helper()
	for _, part := range parts {
		if err := campaigns.SetApproval(client.Context(), id, part, models.Approved); err != nil {
			t.Fatalf("approve %s: %v", part, err)
		}
	}
}

func scheduleIn(t *testing.T, client *laraveltest.Client, run *workflowtest.Run, id int64, in time.Duration) {
	t.Helper()
	approveParts(t, client, id, campaigns.PartPlan, campaigns.PartSegment, campaigns.PartSMS)
	run.Resume(workflows.CommandsFor(id), workflows.Command{Action: workflows.Approve, ScheduledAt: client.Now().Add(in)})
}

func TestTheLifecycleBuildsEveryPartAndOpensReview(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", true)
	fake := fakeLLM(client)
	both := []models.Channel{models.SMS, models.Email}
	fake.ReplyFor("plan", readyPlanResult(both, true))
	scriptParts(fake, both)
	c := newCampaign(t, client)

	run := workflowtest.Start(client, workflows.CampaignLifecycle{CampaignID: c.ID})

	run.AssertStepRan("plan.0").AssertStepRan("segment").AssertStepRan("content.sms").
		AssertStepRan("content.email.A").AssertStepRan("content.email.B").
		AssertWaitingFor(workflows.CommandsFor(c.ID))
	got := campaign(t, client, c.ID)
	if got.Stage != models.StageReview || got.Name != "Kış indirimi" || got.SegmentID == nil || got.PlanVersion != 1 {
		t.Errorf("campaign = stage %s, name %q, segment %v, plan version %d", got.Stage, got.Name, got.SegmentID, got.PlanVersion)
	}
	client.AssertDatabaseCount("campaign_contents", 3)
}

func TestTheLifecycleAsksQuestionsAndPlansWithTheAnswers(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	fake := fakeLLM(client)
	fake.ReplyFor("plan", planning.Result{Status: planning.NeedsClarification, Questions: []planning.Question{
		{ID: "channel", Question: "Hangi kanal?", Reason: "Belli değil"},
	}})
	fake.ReplyFor("plan", readyPlanResult([]models.Channel{models.SMS}, false))
	scriptParts(fake, []models.Channel{models.SMS})
	c := newCampaign(t, client)

	run := workflowtest.Start(client, workflows.CampaignLifecycle{CampaignID: c.ID})
	run.AssertWaitingFor(workflows.AnswersFor(c.ID, 0))
	if got := campaign(t, client, c.ID); got.Stage != models.StageClarifying {
		t.Errorf("stage = %s, want clarifying", got.Stage)
	}

	round, err := campaigns.SaveAnswers(client.Context(), c.ID, []planning.Answer{{QuestionID: "channel", Question: "Hangi kanal?", Answer: "Sadece SMS"}})
	if err != nil || round != 0 {
		t.Fatalf("SaveAnswers = %d, %v", round, err)
	}
	run.Resume(workflows.AnswersFor(c.ID, 0), true).AssertWaitingFor(workflows.CommandsFor(c.ID))

	if !strings.Contains(fake.Requests[1].Messages[0].Text, "Sadece SMS") {
		t.Error("the second plan request should carry the answer")
	}
	if got := campaign(t, client, c.ID); got.Stage != models.StageReview {
		t.Errorf("stage = %s, want review", got.Stage)
	}
}

func TestRegeneratingThePlanMarksSegmentAndContentStale(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)
	fakeLLM(client).ReplyFor("plan", readyPlanResult([]models.Channel{models.SMS}, false))

	run.Resume(workflows.CommandsFor(c.ID), workflows.Command{Action: workflows.Regenerate, Part: campaigns.PartPlan, Feedback: "Daha kısa"}).
		AssertStepRan("regenerate.plan.1")

	got := campaign(t, client, c.ID)
	if got.PlanVersion != 2 || !got.SegmentStale || got.Stage != models.StageReview {
		t.Errorf("campaign = plan version %d, segment stale %v, stage %s", got.PlanVersion, got.SegmentStale, got.Stage)
	}
	client.AssertDatabaseHas("campaign_contents", db.Values{"campaign_id": c.ID, "stale": true})
	if !strings.Contains(fakeLLM(client).Requests[3].Messages[0].Text, "Daha kısa") {
		t.Error("the regeneration request should carry the feedback")
	}
}

func TestAFailedRegenerationKeepsTheRunAndShowsTheError(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)
	for range llm.MaxAttempts {
		fakeLLM(client).ReplyFor("content.sms", map[string]string{"body_text": "Kış " + strings.Repeat("indirimi ", 30)})
	}

	run.Resume(workflows.CommandsFor(c.ID), workflows.Command{Action: workflows.Regenerate, Part: campaigns.PartSMS}).
		AssertWaitingFor(workflows.CommandsFor(c.ID))

	got := campaign(t, client, c.ID)
	if got.LastError == nil || !strings.Contains(*got.LastError, "2 parts") || got.Stage != models.StageReview {
		t.Errorf("campaign = stage %s, last error %v", got.Stage, got.LastError)
	}
}

func TestApprovalWaitsForEveryPart(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)
	approveParts(t, client, c.ID, campaigns.PartPlan, campaigns.PartSegment)

	run.Resume(workflows.CommandsFor(c.ID), workflows.Command{Action: workflows.Approve}).
		AssertWaitingFor(workflows.CommandsFor(c.ID))

	if got := campaign(t, client, c.ID); got.Status != models.Draft {
		t.Errorf("status = %s, want draft while the SMS is not approved", got.Status)
	}
	missing, err := campaigns.Readiness(client.Context(), c.ID)
	if err != nil || len(missing) != 1 || !strings.Contains(missing[0], "SMS içeriği onaylanmadı") {
		t.Errorf("readiness = %v, %v", missing, err)
	}
}

func TestAScheduledCampaignIsSentOnTime(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)

	scheduleIn(t, client, run, c.ID, time.Hour)
	if got := campaign(t, client, c.ID); got.Status != models.Scheduled || got.Stage != models.StageScheduled {
		t.Fatalf("campaign = %s / %s (%s), want scheduled", got.Status, got.Stage, *got.LastError)
	}
	if err := campaigns.SetApproval(client.Context(), c.ID, campaigns.PartSMS, models.Rejected); !errors.Is(err, campaigns.ErrLocked) {
		t.Errorf("editing a scheduled campaign = %v, want ErrLocked", err)
	}

	client.Travel(30 * time.Minute)
	run.Advance().AssertWaitingFor(workflows.CommandsFor(c.ID))
	if n := providerFake(client).Sent(); n != 0 {
		t.Fatalf("sent %d messages before the scheduled time", n)
	}
	client.Travel(31 * time.Minute)
	run.Advance().AssertStepRan("recipients.resolve").AssertStepRan("send.dispatch").
		AssertStepRan("send.progress.0").AssertStepRan("send.complete").AssertWaitingFor(workflows.SummarizeFor(c.ID))

	got := campaign(t, client, c.ID)
	if got.Status != models.Sent || got.Stage != models.StageSent || got.SentAt == nil || got.SendBatchID == nil {
		t.Errorf("campaign = %s / %s, sent at %v, batch %v", got.Status, got.Stage, got.SentAt, got.SendBatchID)
	}
	client.AssertDatabaseHas("messages", db.Values{"campaign_id": c.ID, "status": "sent"})
	if n := providerFake(client).Sent(); n != 1 {
		t.Errorf("sent %d messages, want 1", n)
	}
}

func TestRescheduleMovesTheSendTime(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)
	scheduleIn(t, client, run, c.ID, time.Hour)

	run.Resume(workflows.CommandsFor(c.ID), workflows.Command{Action: workflows.Reschedule, ScheduledAt: client.Now().Add(3 * time.Hour)})
	client.Travel(2 * time.Hour)
	run.Advance().AssertWaitingFor(workflows.CommandsFor(c.ID))
	client.Travel(2 * time.Hour)
	run.Advance().AssertStepRan("send.complete")
}

func TestRevertTakesTheCampaignBackToReview(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)
	scheduleIn(t, client, run, c.ID, time.Hour)

	run.Resume(workflows.CommandsFor(c.ID), workflows.Command{Action: workflows.Revert}).
		AssertWaitingFor(workflows.CommandsFor(c.ID))

	got := campaign(t, client, c.ID)
	if got.Status != models.Draft || got.Stage != models.StageReview || got.ScheduledAt != nil || got.PlanApproval != models.Pending {
		t.Errorf("campaign = %s / %s, scheduled %v, plan %s", got.Status, got.Stage, got.ScheduledAt, got.PlanApproval)
	}
	client.AssertDatabaseHas("campaign_contents", db.Values{"campaign_id": c.ID, "approval": "pending"})

	scheduleIn(t, client, run, c.ID, 0)
	run.AssertStepRan("send.complete")
}

func TestRevertIsRefusedOnceSendingStarted(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := reviewedCampaign(t, client)
	scheduleIn(t, client, run, c.ID, time.Hour)
	got := campaign(t, client, c.ID)
	if err := model.Update(client.Context(), &got, db.Values{"sending_started_at": client.Now()}); err != nil {
		t.Fatal(err)
	}

	run.Resume(workflows.CommandsFor(c.ID), workflows.Command{Action: workflows.Revert})

	if got := campaign(t, client, c.ID); got.Status != models.Scheduled {
		t.Errorf("status = %s, want scheduled", got.Status)
	}
	if _, err := campaigns.Revert(client.Context(), c.ID); !errors.Is(err, campaigns.ErrSendingStarted) {
		t.Errorf("Revert = %v, want ErrSendingStarted", err)
	}
}

func TestARateLimitRetriesTheStepAfterItsWait(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	if err := llm.SaveSettings(client.Context(), llm.Settings{Model: llm.Sonnet}); err != nil {
		t.Fatal(err)
	}
	fake := fakeLLM(client)
	fake.FailFor("plan", &llm.RateLimitError{RetryAfter: 20 * time.Second, Err: errors.New("429")})
	fake.ReplyFor("plan", readyPlanResult([]models.Channel{models.SMS}, false))
	scriptParts(fake, []models.Channel{models.SMS})
	c := newCampaign(t, client)

	run := workflowtest.Start(client, workflows.CampaignLifecycle{CampaignID: c.ID}).AssertRetrying("plan.0")
	client.Travel(21 * time.Second)
	run.Advance().AssertStepTries("plan.0", 2).AssertWaitingFor(workflows.CommandsFor(c.ID))
}

func TestOutputThatKeepsBreakingTheRulesFailsTheCampaign(t *testing.T) {
	client := tests.SignedIn(t)
	fake := fakeLLM(client)
	for range llm.MaxAttempts {
		fake.ReplyFor("plan", planning.Result{Status: planning.Ready})
	}
	c := newCampaign(t, client)

	workflowtest.Start(client, workflows.CampaignLifecycle{CampaignID: c.ID}).AssertFailed().AssertStepTries("plan.0", 1)

	got := campaign(t, client, c.ID)
	if got.Stage != models.StageFailed || got.LastError == nil || got.Status != models.Draft {
		t.Errorf("campaign = %s / %s, last error %v", got.Status, got.Stage, got.LastError)
	}
}

// sentRun runs an SMS campaign through sending; it then waits for its summary.
func sentRun(t *testing.T, client *laraveltest.Client) (models.Campaign, *workflowtest.Run) {
	t.Helper()
	c, run := reviewedCampaign(t, client)
	scheduleIn(t, client, run, c.ID, 0)
	run.AssertWaitingFor(workflows.SummarizeFor(c.ID))

	return c, run
}

func TestTheResultsAreSummarisedWhenTheWindowEnds(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := sentRun(t, client)
	fakeLLM(client).ReplyFor("summary", summaryReply())

	client.Travel(47 * time.Hour)
	run.Advance().AssertWaitingFor(workflows.SummarizeFor(c.ID))
	client.Travel(2 * time.Hour)
	run.Advance().AssertStepRan("summary").AssertCompleted()

	client.AssertDatabaseHas("campaign_insights", db.Values{"campaign_id": c.ID, "source": "window"})
}

func TestTheMarketerCanAskForTheSummarySooner(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := sentRun(t, client)
	fakeLLM(client).ReplyFor("summary", summaryReply())

	run.Resume(workflows.SummarizeFor(c.ID), true).AssertStepRan("summary").AssertCompleted()

	client.AssertDatabaseHas("campaign_insights", db.Values{"campaign_id": c.ID, "source": "manual"})
}

func TestAFailedSummaryIsShownAndTheRunFinishes(t *testing.T) {
	client := tests.SignedIn(t)
	c, run := sentRun(t, client)
	for range llm.MaxAttempts {
		fakeLLM(client).ReplyFor("summary", insights.Output{Summary: "Kısa"})
	}

	run.Resume(workflows.SummarizeFor(c.ID), true).AssertStepRan("summary.failed").AssertCompleted()

	got := campaign(t, client, c.ID)
	if got.Stage != models.StageSent || got.LastError == nil || got.Status != models.Sent {
		t.Errorf("campaign = %s / %s, last error %v", got.Status, got.Stage, got.LastError)
	}
	client.AssertDatabaseCount("campaign_insights", 0)
}
