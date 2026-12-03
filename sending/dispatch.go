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
func Dispatch(ctx context.Context, id int64) error {
	c, err := model.Find[models.Campaign](ctx, id)
	if err != nil || c.SendBatchID != nil {
		return err
	}

	ids, err := db.Table("messages").WhereEq("campaign_id", id).WhereEq("status", models.MessageQueued).
		OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil || len(ids) == 0 {
		return err
	}

	size := max(delivery.From(ctx).ChunkSize, 1)
	var chunks []any
	for from := 0; from < len(ids); from += size {
		chunks = append(chunks, SendChunk{CampaignID: id, MessageIDs: ids[from:min(from+size, len(ids))]})
	}

	batch, err := queue.NewBatch(chunks...).
		Name(fmt.Sprintf("campaign %d send", id)).
		AllowFailures().
		Finally(SendFinished{CampaignID: id}).
		Dispatch(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "campaign send dispatched", "campaign_id", id, "messages", len(ids), "chunks", len(chunks))

	_, err = model.Query[models.Campaign]().WhereEq("id", id).Update(ctx, db.Values{"send_batch_id": string(batch)})

	return err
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
