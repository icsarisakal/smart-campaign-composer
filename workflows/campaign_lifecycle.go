package workflows

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/workflow"

	"app/campaigns"
	"app/insights"
	"app/llm"
	"app/models"
	"app/planning"
	"app/sending"
)

// CampaignLifecycle is one campaign from brief to its results (design.md §7):
// generate the plan (asking the marketer when the brief is unclear), the segment and
// the content; take review commands until the campaign is approved; wait for its
// time while it can still be rescheduled or reverted to draft; send it; and have
// Claude summarise the results once the measurement window ends or the marketer
// asks.
type CampaignLifecycle struct {
	CampaignID int64 `json:"campaign_id"`
}

func (CampaignLifecycle) WorkflowName() string { return "campaigns.lifecycle" }

// Action is what a review command asks for.
type Action string

const (
	Regenerate Action = "regenerate"
	Approve    Action = "approve"
	Reschedule Action = "reschedule"
	Revert     Action = "revert"
)

// Command arrives in the campaign's inbox from the review screen.
type Command struct {
	Action      Action         `json:"action"`
	Part        campaigns.Part `json:"part,omitempty"`
	Feedback    string         `json:"feedback,omitempty"`
	ScheduledAt time.Time      `json:"scheduled_at,omitzero"`
}

// CommandsFor is the inbox every review command goes to. The run claims it when it
// starts, so commands sent while Claude is still writing wait their turn.
func CommandsFor(campaignID int64) workflow.Token[Command] {
	return workflow.Token[Command](fmt.Sprintf("campaigns.%d.commands", campaignID))
}

// SummarizeFor asks for the campaign's summary before its window ends. The run
// claims it when it starts, so a request sent while the campaign is still going out
// is kept.
func SummarizeFor(campaignID int64) workflow.Token[bool] {
	return workflow.Token[bool](fmt.Sprintf("campaigns.%d.summarize", campaignID))
}

// AnswersFor resumes the run once the marketer has answered round's questions.
func AnswersFor(campaignID int64, round int) workflow.Token[bool] {
	return workflow.Token[bool](fmt.Sprintf("campaigns.%d.answers.%d", campaignID, round))
}

const maxClarificationRounds = 3

// sendCheckInterval is how often a sending run checks its batch, in case the
// batch's callback could not wake it.
const sendCheckInterval = 2 * time.Minute

var generation = []workflow.StepOption{workflow.Timeout(3 * time.Minute)}

func (c CampaignLifecycle) Handle(run *workflow.Run) error {
	plan, err := c.plan(run)
	if err != nil {
		return err
	}
	if err := c.build(run, plan); err != nil {
		return err
	}

	commands := run.Inbox(CommandsFor(c.CampaignID))
	n := 0
	for {
		if err := c.review(run, commands, &n); err != nil {
			return err
		}
		reverted, err := c.wait(run, commands, &n)
		if err != nil {
			return err
		}
		if !reverted {
			break
		}
	}

	return c.send(run)
}

// Failed keeps the campaign a draft with the error, for the review screen's retry.
func (c CampaignLifecycle) Failed(ctx context.Context, err error) error {
	return campaigns.MarkFailed(ctx, c.CampaignID, err)
}

// plan writes the plan, asking the marketer up to three rounds of questions.
func (c CampaignLifecycle) plan(run *workflow.Run) (planning.Plan, error) {
	for round := 0; ; round++ {
		result, err := run.Step(fmt.Sprintf("plan.%d", round), func(ctx context.Context) (planning.Result, error) {
			result, err := campaigns.Plan(ctx, c.CampaignID, "")
			return result, stepError(err)
		}, generation...)
		if err != nil {
			return planning.Plan{}, err
		}
		if result.Status == planning.Ready {
			return *result.Plan, nil
		}
		if round == maxClarificationRounds-1 {
			return planning.Plan{}, errors.New("the brief is still unclear after three rounds of questions")
		}
		if _, err := run.WaitFor(AnswersFor(c.CampaignID, round)); err != nil {
			return planning.Plan{}, err
		}
	}
}

// build writes the segment, then every content part at once, and opens review.
func (c CampaignLifecycle) build(run *workflow.Run, plan planning.Plan) error {
	if err := run.Do("segment", c.call(func(ctx context.Context, id int64) error { return campaigns.Segment(ctx, id, "") }), generation...); err != nil {
		return err
	}

	var tasks []*workflow.Task[bool]
	for _, part := range campaigns.ContentParts(plan) {
		tasks = append(tasks, run.Go("content."+string(part), func(ctx context.Context) (bool, error) {
			// The parts write in transactions of their own; where the run itself is in
			// one, as in tests, their queries must take turns.
			return true, stepError(writeContent(db.Concurrent(ctx), c.CampaignID, part, ""))
		}, generation...))
	}
	for _, task := range tasks {
		if _, err := task.Wait(); err != nil {
			return err
		}
	}

	return run.Do("open review", c.call(campaigns.OpenReview))
}

// review takes commands until an approval schedules the campaign. A regeneration that
// fails keeps the run alive: the error is shown and the marketer may try again.
func (c CampaignLifecycle) review(run *workflow.Run, commands *workflow.Inbox[Command], n *int) error {
	for {
		command, err := commands.Next()
		if err != nil {
			return err
		}
		*n++

		switch command.Action {
		case Regenerate:
			name := fmt.Sprintf("regenerate.%s.%d", command.Part, *n)
			err := run.Do(name, func(ctx context.Context) error {
				if err := regenerate(ctx, c.CampaignID, command); err != nil {
					return stepError(err)
				}
				return campaigns.OpenReview(ctx, c.CampaignID)
			}, generation...)
			if failed, ok := errors.AsType[*workflow.StepFailedError](err); ok {
				err = run.Do(name+".failed", func(ctx context.Context) error {
					return campaigns.RecordError(ctx, c.CampaignID, failed.Error())
				})
			}
			if err != nil {
				return err
			}

		case Approve:
			missing, err := run.Step(fmt.Sprintf("approve.%d", *n), func(ctx context.Context) ([]string, error) {
				return campaigns.Approve(ctx, c.CampaignID, command.ScheduledAt)
			})
			if err != nil {
				return err
			}
			if len(missing) == 0 {
				return nil
			}
		}
	}
}

// wait sleeps until the scheduled time while listening for reschedules and reverts.
// It reports whether the campaign went back to draft.
func (c CampaignLifecycle) wait(run *workflow.Run, commands *workflow.Inbox[Command], n *int) (bool, error) {
	for {
		*n++
		// Step results go through JSON, which has no encoding for time.Duration...
		remainingMS, err := run.Step(fmt.Sprintf("schedule.window.%d", *n), func(ctx context.Context) (int64, error) {
			remaining, err := campaigns.Remaining(ctx, c.CampaignID)
			return remaining.Milliseconds(), err
		})
		if err != nil || remainingMS <= 0 {
			return false, err
		}

		command, received, err := commands.NextWithin(time.Duration(remainingMS) * time.Millisecond)
		if err != nil || !received {
			return false, err
		}

		switch command.Action {
		case Reschedule:
			if err := run.Do(fmt.Sprintf("reschedule.%d", *n), func(ctx context.Context) error {
				return campaigns.Reschedule(ctx, c.CampaignID, command.ScheduledAt)
			}); err != nil {
				return false, err
			}

		case Revert:
			reverted, err := run.Step(fmt.Sprintf("revert.%d", *n), func(ctx context.Context) (bool, error) {
				reverted, err := campaigns.Revert(ctx, c.CampaignID)
				if errors.Is(err, campaigns.ErrSendingStarted) {
					return false, nil
				}
				return reverted, err
			})
			if err != nil || reverted {
				return reverted, err
			}
		}
	}
}

// send writes the messages, queues them in chunks, waits until every chunk has run
// and marks the campaign sent. A cancelled campaign stops before anything is sent;
// the run is cancelled with it.
func (c CampaignLifecycle) send(run *workflow.Run) error {
	started, err := run.Step("recipients.resolve", func(ctx context.Context) (sending.Started, error) {
		return sending.Start(ctx, c.CampaignID)
	})
	if err != nil || !started.Proceed {
		return err
	}
	if err := run.Do("send.dispatch", c.call(sending.Dispatch)); err != nil {
		return err
	}

	sent := run.Inbox(sending.SentFor(c.CampaignID))
	for n := 0; ; n++ {
		finished, err := run.Step(fmt.Sprintf("send.progress.%d", n), func(ctx context.Context) (bool, error) {
			return sending.Finished(ctx, c.CampaignID)
		})
		if err != nil {
			return err
		}
		if finished {
			break
		}
		if _, _, err := sent.NextWithin(sendCheckInterval); err != nil {
			return err
		}
	}

	if err := run.Do("send.complete", c.call(sending.Complete)); err != nil {
		return err
	}

	return c.summarize(run)
}

// summarize waits until the measurement window ends, or until the marketer asks
// sooner, and has Claude write the summary. A summary that fails is shown on the
// campaign; the marketer can ask again, which no longer goes through this run.
func (c CampaignLifecycle) summarize(run *workflow.Run) error {
	remainingMS, err := run.Step("summary.window", func(ctx context.Context) (int64, error) {
		remaining, err := insights.Remaining(ctx, c.CampaignID)
		return remaining.Milliseconds(), err
	})
	if err != nil {
		return err
	}

	source := models.FromWindow
	if remainingMS > 0 {
		_, asked, err := run.Inbox(SummarizeFor(c.CampaignID)).NextWithin(time.Duration(remainingMS) * time.Millisecond)
		if err != nil {
			return err
		}
		if asked {
			source = models.FromUser
		}
	}

	err = run.Do("summary", func(ctx context.Context) error {
		_, err := insights.Summarize(ctx, c.CampaignID, source)
		return stepError(err)
	}, generation...)
	if failed, ok := errors.AsType[*workflow.StepFailedError](err); ok {
		return run.Do("summary.failed", func(ctx context.Context) error {
			return insights.RecordFailure(ctx, c.CampaignID, failed)
		})
	}

	return err
}

func regenerate(ctx context.Context, campaignID int64, command Command) error {
	if command.Part == campaigns.PartPlan {
		_, err := campaigns.Plan(ctx, campaignID, command.Feedback)
		return err
	}
	if command.Part == campaigns.PartSegment {
		return campaigns.Segment(ctx, campaignID, command.Feedback)
	}

	return writeContent(ctx, campaignID, command.Part, command.Feedback)
}

func writeContent(ctx context.Context, campaignID int64, part campaigns.Part, feedback string) error {
	switch part {
	case campaigns.PartSMS:
		return campaigns.SMS(ctx, campaignID, feedback)
	case campaigns.PartEmailA:
		return campaigns.Email(ctx, campaignID, models.VariantA, feedback)
	case campaigns.PartEmailB:
		return campaigns.Email(ctx, campaignID, models.VariantB, feedback)
	}

	return workflow.Fatal(fmt.Errorf("unknown part %q", part))
}

func (c CampaignLifecycle) call(fn func(context.Context, int64) error) func(context.Context) error {
	return func(ctx context.Context) error {
		return stepError(fn(ctx, c.CampaignID))
	}
}

// stepError tells the workflow how to retry a step: after Claude's retry-after on a
// rate limit or outage, never on output that broke the rules or was refused, since
// running the same request again would cost the same and fail the same.
func stepError(err error) error {
	if err == nil {
		return nil
	}
	if wait, ok := llm.RetryAfter(err); ok {
		if wait <= 0 {
			wait = 30 * time.Second
		}
		return workflow.RetryAfter(wait, err)
	}
	_, invalid := errors.AsType[*llm.InvalidOutputError](err)
	_, refused := errors.AsType[*llm.RefusalError](err)
	if invalid || refused || errors.Is(err, campaigns.ErrNeedsAnswers) || errors.Is(err, campaigns.ErrBusy) {
		return workflow.Fatal(err)
	}

	return err
}
