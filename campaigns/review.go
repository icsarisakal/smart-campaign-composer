package campaigns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/audit"
	"app/brand"
	"app/content"
	"app/models"
	"app/planning"
	"app/segment"
)

// Readiness lists, in Turkish for the review screen, what still stops the campaign
// from being scheduled. An empty list means it can be approved.
func Readiness(ctx context.Context, id int64) ([]string, error) {
	c, err := find(ctx, id)
	if err != nil {
		return nil, err
	}

	return readiness(ctx, c)
}

func readiness(ctx context.Context, c models.Campaign) ([]string, error) {
	var missing []string
	if c.Status != models.Draft {
		return []string{"Kampanya taslak değil."}, nil
	}
	plan, ok := PlanOf(c)
	if !ok {
		return []string{"Plan henüz yok."}, nil
	}
	if c.PlanApproval != models.Approved {
		missing = append(missing, "Plan onaylanmadı.")
	}

	switch {
	case c.SegmentID == nil:
		missing = append(missing, "Segment henüz yok.")
	case c.SegmentStale:
		missing = append(missing, "Segment eski plana göre; yeniden üretin ya da düzenleyin.")
	case c.SegmentApproval != models.Approved:
		missing = append(missing, "Segment onaylanmadı.")
	default:
		s, err := model.Find[models.Segment](ctx, *c.SegmentID)
		if err != nil {
			return nil, err
		}
		if s.EstimatedSize == nil || *s.EstimatedSize == 0 {
			missing = append(missing, "Segmentte ulaşılabilir müşteri yok.")
		}
	}

	for _, part := range ContentParts(plan) {
		stored, err := contentFor(ctx, c.ID, part)
		if err != nil {
			return nil, err
		}
		switch {
		case stored == nil:
			missing = append(missing, fmt.Sprintf("%s içeriği yok; üretin.", label(part)))
		case stored.Stale:
			missing = append(missing, fmt.Sprintf("%s içeriği eski; yeniden üretin ya da düzenleyin.", label(part)))
		case stored.Approval != models.Approved:
			missing = append(missing, fmt.Sprintf("%s içeriği onaylanmadı.", label(part)))
		}
	}

	return missing, nil
}

func label(part Part) string {
	switch part {
	case PartSMS:
		return "SMS"
	case PartEmailA:
		return "E-posta A"
	case PartEmailB:
		return "E-posta B"
	case PartSegment:
		return "Segment"
	}

	return "Plan"
}

// Approve schedules the campaign for at (now if at is in the past) once every part is
// approved. It returns the reasons it cannot instead of an error.
func Approve(ctx context.Context, id int64, at time.Time) ([]string, error) {
	var missing []string
	err := db.Transaction(ctx, func(ctx context.Context) error {
		c, err := model.Query[models.Campaign]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if missing, err = readiness(ctx, c); err != nil || len(missing) > 0 {
			return err
		}

		now := date.Now(ctx)
		if at.Before(now) {
			at = now
		}

		if err := model.Update(ctx, &c, db.Values{
			"status": models.Scheduled, "stage": models.StageScheduled, "scheduled_at": at, "last_error": nil,
		}); err != nil {
			return err
		}

		return journal(ctx, id, models.ByUser, "scheduled",
			map[string]any{"status": audit.Change(models.Draft, models.Scheduled), "scheduled_at": at},
			"Onaylandı ve "+istanbul(at)+" için planlandı.")
	})

	return missing, err
}

// Remaining is how long until a scheduled campaign goes out; zero when it is due.
func Remaining(ctx context.Context, id int64) (time.Duration, error) {
	c, err := find(ctx, id)
	if err != nil || c.ScheduledAt == nil {
		return 0, err
	}

	return max(c.ScheduledAt.Sub(date.Now(ctx)), 0), nil
}

// Reschedule moves a scheduled campaign to at.
func Reschedule(ctx context.Context, id int64, at time.Time) error {
	c, err := find(ctx, id)
	if err != nil || c.Status != models.Scheduled {
		return err
	}

	if now := date.Now(ctx); at.Before(now) {
		at = now
	}

	previous := c.ScheduledAt

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &c, db.Values{"scheduled_at": at}); err != nil {
			return err
		}

		return journal(ctx, id, models.ByUser, "rescheduled",
			map[string]any{"scheduled_at": audit.Change(previous, at)}, "Gönderim zamanı "+istanbul(at)+" oldu.")
	})
}

// istanbul formats t as the marketer reads it.
func istanbul(t time.Time) string {
	location, err := time.LoadLocation("Europe/Istanbul")
	if err != nil {
		return t.UTC().Format("02.01.2006 15:04 UTC")
	}

	return t.In(location).Format("02.01.2006 15:04")
}

// Revert takes a scheduled campaign back to draft, unless sending has started, and
// asks for every part to be approved again. The row lock serialises it with the step
// that starts sending.
func Revert(ctx context.Context, id int64) (bool, error) {
	reverted := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		c, err := model.Query[models.Campaign]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if c.SendingStartedAt != nil {
			return ErrSendingStarted
		}
		if c.Status != models.Scheduled {
			return nil
		}

		if err := model.Update(ctx, &c, db.Values{
			"status": models.Draft, "stage": models.StageReview, "scheduled_at": nil,
			"plan_approval": models.Pending, "segment_approval": models.Pending,
		}); err != nil {
			return err
		}
		if _, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", id).Update(ctx, db.Values{"approval": models.Pending}); err != nil {
			return err
		}
		reverted = true

		return journal(ctx, id, models.ByUser, "reverted", map[string]any{"status": audit.Change(models.Scheduled, models.Draft)},
			"Taslağa geri alındı; bütün parçalar yeniden onay bekliyor.")
	})

	return reverted, err
}

// OpenReview marks the campaign ready for the marketer and clears an earlier error.
func OpenReview(ctx context.Context, id int64) error {
	return setStage(ctx, id, models.StageReview, nil)
}

// MarkFailed records a workflow that failed for good. The campaign stays a draft.
func MarkFailed(ctx context.Context, id int64, cause error) error {
	if err := setStage(ctx, id, models.StageFailed, new(cause.Error())); err != nil {
		return err
	}

	return journal(ctx, id, models.BySystem, "failed", map[string]any{"error": cause.Error()}, "İşlem başarısız oldu: "+cause.Error())
}

// RecordError keeps a failed regeneration's error on the campaign and reopens review.
func RecordError(ctx context.Context, id int64, cause string) error {
	return setStage(ctx, id, models.StageReview, &cause)
}

// StartRegenerating shows the campaign as busy until the workflow has rewritten part.
func StartRegenerating(ctx context.Context, id int64) error {
	if _, err := editable(ctx, id); err != nil {
		return err
	}

	return setStage(ctx, id, models.StageGenerating, nil)
}

func setStage(ctx context.Context, id int64, stage models.Stage, lastError *string) error {
	_, err := model.Query[models.Campaign]().WhereEq("id", id).
		Update(ctx, db.Values{"stage": stage, "last_error": lastError})

	return err
}

// CancelledReason is kept on the messages a cancellation stops.
const CancelledReason = "kampanya iptal edildi"

// Cancel cancels a draft or scheduled campaign, also while it is being sent: its
// queued messages are skipped and its send batch is cancelled, so the chunks not
// yet started never run. A chunk that is running checks the campaign before each
// message and stops too.
func Cancel(ctx context.Context, id int64) error {
	var batch *string
	err := db.Transaction(ctx, func(ctx context.Context) error {
		c, err := model.Query[models.Campaign]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if c.Status == models.Sent || c.Status == models.Cancelled {
			return ErrLocked
		}
		batch = c.SendBatchID

		previous := c.Status
		if err := model.Update(ctx, &c, db.Values{"status": models.Cancelled, "stage": models.StageCancelled}); err != nil {
			return err
		}
		skipped, err := model.Query[models.Message]().WhereEq("campaign_id", id).WhereEq("status", models.MessageQueued).
			Update(ctx, db.Values{"status": models.MessageSkipped, "error": CancelledReason})
		if err != nil {
			return err
		}

		return journal(ctx, id, models.ByUser, "cancelled",
			map[string]any{"status": audit.Change(previous, models.Cancelled), "skipped_messages": skipped}, "Kampanya iptal edildi.")
	})
	if err != nil || batch == nil {
		return err
	}

	return queue.CancelBatch(ctx, queue.BatchID(*batch))
}

// SetApproval records the marketer's decision on one part.
func SetApproval(ctx context.Context, id int64, part Part, approval models.Approval) error {
	c, err := editable(ctx, id)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		previous, err := setApproval(ctx, c, part, approval)
		if err != nil || previous == approval {
			return err
		}

		return journal(ctx, id, models.ByUser, "approval.changed",
			map[string]any{"part": part, "approval": audit.Change(previous, approval)},
			fmt.Sprintf("%s: %s.", label(part), approvalLabels[approval]))
	})
}

var approvalLabels = map[models.Approval]string{
	models.Approved: "onaylandı",
	models.Rejected: "reddedildi",
	models.Pending:  "onay bekliyor",
}

func setApproval(ctx context.Context, c models.Campaign, part Part, approval models.Approval) (models.Approval, error) {
	switch part {
	case PartPlan:
		previous := c.PlanApproval
		return previous, model.Update(ctx, &c, db.Values{"plan_approval": approval})
	case PartSegment:
		if approval == models.Approved && c.SegmentStale {
			return "", fmt.Errorf("the segment was built from an older plan; regenerate or edit it first")
		}
		previous := c.SegmentApproval
		return previous, model.Update(ctx, &c, db.Values{"segment_approval": approval})
	}

	stored, err := contentFor(ctx, c.ID, part)
	if err != nil {
		return "", err
	}
	if stored == nil {
		return "", fmt.Errorf("%s has no content yet", part)
	}
	if approval == models.Approved && stored.Stale {
		return "", fmt.Errorf("%s was written for an older plan; regenerate or edit it first", part)
	}

	previous := stored.Approval

	return previous, model.Update(ctx, stored, db.Values{"approval": approval})
}

// UpdatePlan saves the marketer's edit of the plan. Like a regeneration, it marks the
// segment and content stale.
func UpdatePlan(ctx context.Context, id int64, plan planning.Plan) ([]string, error) {
	c, err := editable(ctx, id)
	if err != nil {
		return nil, err
	}
	if problems := planning.Validate(planning.Result{Status: planning.Ready, Questions: []planning.Question{}, Plan: &plan}); len(problems) > 0 {
		return problems, nil
	}

	if err := savePlan(ctx, &c, plan, true, models.ByUser, ""); err != nil {
		return nil, err
	}

	return nil, setStage(ctx, id, models.StageReview, nil)
}

// UpdateSegment saves the marketer's edit of the segment definition.
func UpdateSegment(ctx context.Context, id int64, def segment.Definition) ([]string, error) {
	c, err := editable(ctx, id)
	if err != nil {
		return nil, err
	}
	plan, ok := PlanOf(c)
	if !ok {
		return []string{"the campaign has no plan yet"}, nil
	}
	catalog, err := segment.Load(ctx)
	if err != nil {
		return nil, err
	}
	if problems := segment.Validate(def, catalog); len(problems) > 0 {
		return problems, nil
	}

	return nil, storeSegment(ctx, &c, plan, catalog, def, models.ByUser, "")
}

// UpdateSMS saves the marketer's edit of the SMS body.
func UpdateSMS(ctx context.Context, id int64, body string) ([]string, error) {
	c, err := editable(ctx, id)
	if err != nil {
		return nil, err
	}
	b, err := brand.Load(ctx)
	if err != nil {
		return nil, err
	}
	audience, err := smsAudience(ctx, c)
	if err != nil {
		return nil, err
	}
	if problems := content.CheckSMS(body, b.SMSOptOut, audience); len(problems) > 0 {
		return problems, nil
	}

	return nil, storeSMS(ctx, c.ID, content.MeasureSMS(body, b.SMSOptOut, audience), models.ByUser, "")
}

// UpdateEmail saves the marketer's edit of an e-mail variant and renders it again.
func UpdateEmail(ctx context.Context, id int64, variant models.Variant, blocks content.EmailBlocks) ([]string, error) {
	c, err := editable(ctx, id)
	if err != nil {
		return nil, err
	}
	b, err := brand.Load(ctx)
	if err != nil {
		return nil, err
	}
	if problems := content.CheckEmail(blocks, b); len(problems) > 0 {
		return problems, nil
	}

	return nil, storeEmail(ctx, c, b, variant, blocks, models.ByUser, "")
}

// ErrNoQuestions rejects answers when Claude is not waiting for any.
var ErrNoQuestions = errors.New("the campaign has no open questions")

// SaveAnswers records the marketer's answers to the open round of questions and
// returns the round, whose token the caller resumes.
func SaveAnswers(ctx context.Context, id int64, answers []planning.Answer) (int, error) {
	round := -1
	err := db.Transaction(ctx, func(ctx context.Context) error {
		c, err := model.Query[models.Campaign]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		rounds := RoundsOf(c)
		if c.Stage != models.StageClarifying || len(rounds) == 0 || len(rounds[len(rounds)-1].Answers) > 0 {
			return ErrNoQuestions
		}
		round = len(rounds) - 1
		rounds[round].Answers = answers

		encoded, err := json.Marshal(rounds)
		if err != nil {
			return err
		}

		if err := model.Update(ctx, &c, db.Values{"clarifications": db.NewJSON(json.RawMessage(encoded)), "stage": models.StageGenerating}); err != nil {
			return err
		}

		return journal(ctx, id, models.ByUser, "plan.answered", map[string]any{"round": round, "answers": answers},
			"Claude'un soruları cevaplandı.")
	})

	return round, err
}

// PrepareRetry shows a failed campaign as being generated again.
func PrepareRetry(ctx context.Context, id int64) error {
	return setStage(ctx, id, models.StageGenerating, nil)
}
