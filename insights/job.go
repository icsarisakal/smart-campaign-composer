package insights

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/queue"

	"app/llm"
	"app/models"
)

// SummarizeCampaign writes another summary at the marketer's request, once the
// campaign's run has finished.
type SummarizeCampaign struct {
	CampaignID int64 `json:"campaign_id"`
}

func (SummarizeCampaign) JobName() string { return "insights.summarize" }

func (SummarizeCampaign) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{30 * time.Second, 2 * time.Minute}, Timeout: 5 * time.Minute}
}

// Handle does not retry output that broke the rules or was refused: the same
// request would cost the same and fail the same.
func (j SummarizeCampaign) Handle(ctx context.Context) error {
	_, err := Summarize(ctx, j.CampaignID, models.FromUser)
	_, invalid := errors.AsType[*llm.InvalidOutputError](err)
	_, refused := errors.AsType[*llm.RefusalError](err)
	if invalid || refused || errors.Is(err, ErrNotSent) {
		return queue.Fail(err)
	}

	return err
}

func (j SummarizeCampaign) Failed(ctx context.Context, err error) error {
	return RecordFailure(ctx, j.CampaignID, err)
}
