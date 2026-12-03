package sending

import (
	"context"
	"fmt"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/workflow"

	"app/activity"
	"app/audit"
	"app/delivery"
	"app/models"
)

// SentFor is resumed when every chunk of the campaign's send has finished. The
// campaign's run claims it when it starts, so a batch that finishes before the run
// waits is not missed.
func SentFor(campaignID int64) workflow.Token[bool] {
	return workflow.Token[bool](fmt.Sprintf("campaigns.%d.sent", campaignID))
}

// Dispatch queues the campaign's messages as one batch of SendChunk jobs and keeps
// the batch's ID on the campaign. It dispatches once: when the campaign already has
// a batch, it does nothing.
//
// Each chunk holds one channel's messages, and the channels take turns in the batch.
// Every channel has a rate limit of its own, so workers busy with SMS chunks alone
// would leave the e-mail rate unused until the SMS was done.
func Dispatch(ctx context.Context, id int64) error {
	c, err := model.Find[models.Campaign](ctx, id)
	if err != nil || c.SendBatchID != nil {
		return err
	}

	messages, err := db.Select[queuedMessage](ctx, `select id, channel from messages
		where campaign_id = ? and status = 'queued' order by id`, id)
	if err != nil || len(messages) == 0 {
		return err
	}

	chunks := Chunks(id, messages, max(delivery.From(ctx).ChunkSize, 1))

	batch, err := queue.NewBatch(chunks...).
		Name(fmt.Sprintf("campaign %d send", id)).
		AllowFailures().
		Finally(SendFinished{CampaignID: id}).
		Dispatch(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "campaign send dispatched", "campaign_id", id, "messages", len(messages), "chunks", len(chunks))

	_, err = model.Query[models.Campaign]().WhereEq("id", id).Update(ctx, db.Values{"send_batch_id": string(batch)})

	return err
}

type queuedMessage struct {
	ID      int64
	Channel models.Channel
}

// Chunks cuts each channel's messages, in order, into chunks of size, and lays the
// channels' chunks out in turn: SMS, e-mail, SMS, e-mail...
func Chunks(campaignID int64, messages []queuedMessage, size int) []any {
	byChannel := map[models.Channel][]int64{}
	var order []models.Channel
	for _, m := range messages {
		if _, seen := byChannel[m.Channel]; !seen {
			order = append(order, m.Channel)
		}
		byChannel[m.Channel] = append(byChannel[m.Channel], m.ID)
	}

	var chunks []any
	for offset := 0; ; offset += size {
		added := false
		for _, ch := range order {
			ids := byChannel[ch]
			if offset >= len(ids) {
				continue
			}
			chunks = append(chunks, SendChunk{CampaignID: campaignID, MessageIDs: ids[offset:min(offset+size, len(ids))]})
			added = true
		}
		if !added {
			return chunks
		}
	}
}

// Finished reports whether every chunk of the campaign's send has run, whether or
// not it succeeded. A campaign with no messages to send has nothing to wait for.
func Finished(ctx context.Context, id int64) (bool, error) {
	c, err := model.Find[models.Campaign](ctx, id)
	if err != nil {
		return false, err
	}
	if c.SendBatchID == nil {
		return true, nil
	}

	batch, found, err := queue.FindBatch(ctx, queue.BatchID(*c.SendBatchID))
	if err != nil || !found {
		return !found, err
	}

	return batch.Finished() || batch.Cancelled(), nil
}

// Complete marks a campaign whose send has finished as sent.
func Complete(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		c, err := model.Query[models.Campaign]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil || c.Status != models.Scheduled {
			return err
		}
		if err := model.Update(ctx, &c, db.Values{"status": models.Sent, "stage": models.StageSent, "sent_at": date.Now(ctx)}); err != nil {
			return err
		}

		type outcome struct {
			Sent, Failed, Skipped int64
		}
		o, err := db.SelectOne[outcome](ctx, `select
				count(*) filter (where status in ('sent', 'delivered')) as sent,
				count(*) filter (where status = 'failed') as failed,
				count(*) filter (where status = 'skipped') as skipped
			from messages where campaign_id = ?`, id)
		if err != nil {
			return err
		}

		return journal(ctx, id, "sent", map[string]any{"sent": o.Sent, "failed": o.Failed, "skipped": o.Skipped},
			fmt.Sprintf("Gönderim bitti: %d gönderildi, %d başarısız, %d atlandı.", o.Sent, o.Failed, o.Skipped))
	})
}

// journal records a step of sending, done by the application on its own.
func journal(ctx context.Context, id int64, action string, diff map[string]any, line string) error {
	if err := audit.Record(ctx, audit.Entry{EntityType: audit.Campaign, EntityID: id, Action: action, Actor: models.BySystem, Diff: diff}); err != nil {
		return err
	}
	activity.Log(ctx, id, models.BySystem, action, line, diff)

	return nil
}

// SendFinished is the send batch's callback: it wakes the campaign's run.
type SendFinished struct {
	CampaignID int64 `json:"campaign_id"`
}

func (SendFinished) JobName() string { return "sending.finished" }

func (f SendFinished) Finally(ctx context.Context, batch *queue.Batch) error {
	slog.InfoContext(ctx, "campaign send finished",
		"campaign_id", f.CampaignID, "chunks", batch.TotalJobs, "failed_chunks", batch.FailedJobs)

	// A cancelled run no longer listens; nothing is left to wake.
	_, err := workflow.Resume(ctx, SentFor(f.CampaignID), true)

	return err
}
