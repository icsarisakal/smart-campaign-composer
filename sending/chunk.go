package sending

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/rate"

	"app/brand"
	"app/campaigns"
	"app/delivery"
	"app/metrics"
	"app/models"
)

// Reasons a queued message is skipped at send time, kept in messages.error.
const (
	reasonCancelled  = campaigns.CancelledReason
	reasonNoConsent  = "izin geri çekildi"
	reasonSuppressed = "adres kara listede"
	reasonCapped     = "frekans sınırı"
)

// maxThrottleWait is the longest a chunk waits for the rate limit in place. Waits
// that short are the limit's spacing between two messages; a longer one means the
// rate is used up elsewhere, and the job goes back on the queue until it frees up.
const maxThrottleWait = 500 * time.Millisecond

// SendChunk sends some of a campaign's queued messages. A message that is no longer
// queued is left alone, so a retried or released chunk picks up where it stopped.
type SendChunk struct {
	CampaignID int64   `json:"campaign_id"`
	MessageIDs []int64 `json:"message_ids"`
}

func (SendChunk) JobName() string { return "sending.chunk" }

// JobOptions retry a provider outage with growing waits for up to an hour; releases
// for the rate limit do not count as errors.
func (SendChunk) JobOptions() queue.Options {
	return queue.Options{
		RetryFor:  time.Hour,
		MaxErrors: 5,
		Backoff:   []time.Duration{5 * time.Second, 30 * time.Second, 2 * time.Minute, 5 * time.Minute},
		Timeout:   10 * time.Minute,
	}
}

type recipient struct {
	ID                int64
	Channel           models.Channel
	ToAddress         string
	CampaignContentID int64
	IdempotencyKey    string
	FirstName         string
}

type tally struct {
	sent, failed, skipped, retry int
}

// maxRetryStreak is how many messages in a row may fail for the moment before the
// chunk stops: a few scattered failures are retried with the job, but a streak
// means the provider is down and there is no point in going on now.
const maxRetryStreak = 5

func (j SendChunk) Handle(ctx context.Context) error {
	started := time.Now()
	defer func() { metrics.ChunkDuration.Observe(time.Since(started).Seconds()) }()
	service := delivery.From(ctx)

	compose, err := composerFor(ctx, j.CampaignID, service.WebhookSecret)
	if err != nil {
		return err
	}
	skipped, err := j.skipIneligible(ctx)
	if err != nil {
		return err
	}

	recipients, err := db.Select[recipient](ctx, `select m.id, m.channel, m.to_address, m.campaign_content_id,
			m.idempotency_key, cu.first_name
		from messages m join customers cu on cu.id = m.customer_id
		where m.id = any(?) and m.status = 'queued'
		order by m.id`, j.MessageIDs)
	if err != nil {
		return err
	}

	t := tally{skipped: skipped}
	defer func() {
		slog.InfoContext(ctx, "send chunk finished",
			"campaign_id", j.CampaignID, "messages", len(j.MessageIDs),
			"sent", t.sent, "failed", t.failed, "skipped", t.skipped, "retry", t.retry,
			"duration_ms", time.Since(started).Milliseconds())
	}()

	// A message the provider cannot take right now stays queued and the chunk goes
	// on; the job then fails, so a retry sends only what is left.
	var retry error
	streak := 0
	for _, r := range recipients {
		if err := throttle(ctx, r.Channel, service.Limits.Of(r.Channel)); err != nil {
			return err
		}
		failed, err := j.send(ctx, service, compose, r, &t)
		if err != nil {
			return err
		}
		if failed == nil {
			streak = 0
			continue
		}
		t.retry++
		retry = failed
		if streak++; streak == maxRetryStreak {
			return failed
		}
	}

	return retry
}

// Failed gives up on the chunk's messages that are still queued once its retries
// are spent, so the campaign can finish.
func (j SendChunk) Failed(ctx context.Context, err error) error {
	_, updateErr := db.Exec(ctx, `update messages set status = 'failed', error = ?, updated_at = ?
		where id = any(?) and status = 'queued'`,
		"gönderilemedi: "+err.Error(), date.Now(ctx).UTC(), j.MessageIDs)

	return updateErr
}

// skipIneligible drops, in one statement, the queued messages that may no longer be
// sent: the campaign was cancelled, the customer withdrew consent, the address was
// suppressed, or another campaign reached the customer within the frequency cap.
func (j SendChunk) skipIneligible(ctx context.Context) (int, error) {
	c, err := model.Find[models.Campaign](ctx, j.CampaignID)
	if err != nil {
		return 0, err
	}
	def, err := campaigns.DefinitionOf(ctx, c)
	if err != nil {
		return 0, err
	}
	now := date.Now(ctx).UTC()

	capped := "false"
	args := []any{now, reasonCancelled, reasonNoConsent, reasonSuppressed}
	if days := def.Exclude.FreqCapDays; days > 0 {
		capped = `exists (select 1 from messages o
			where o.customer_id = m.customer_id and o.channel = m.channel
				and o.campaign_id <> m.campaign_id and o.sent_at >= ?::timestamp)`
		args = append(args, now.AddDate(0, 0, -days))
	}
	args = append(args, reasonCapped, j.MessageIDs)

	channels, err := db.Select[models.Channel](ctx, fmt.Sprintf(`update messages m set status = 'skipped', error = r.reason, updated_at = ?::timestamp
		from (
			select m.id, case
				when c.status = 'cancelled' then ?
				when not coalesce(cc.status = 'opt_in', false) then ?
				when exists (select 1 from suppressions sp where sp.channel = m.channel and sp.address = m.to_address) then ?
				when %s then ?
			end as reason
			from messages m
			join campaigns c on c.id = m.campaign_id
			left join customer_consents cc on cc.customer_id = m.customer_id and cc.channel = m.channel
			where m.id = any(?) and m.status = 'queued'
		) r
		where m.id = r.id and r.reason is not null
		returning m.channel`, capped), args...)
	for _, ch := range channels {
		metrics.MessagesSent.WithLabelValues(string(ch), "skipped").Inc()
	}

	return len(channels), err
}

// throttle takes a slot of the provider's rate, waiting for it when the wait is
// short. A longer wait is returned as the rate limit's error, which puts the job
// back on the queue until the limit allows it.
func throttle(ctx context.Context, ch models.Channel, perSecond int) error {
	for range 100 {
		_, err := rate.Attempt(ctx, "provider:"+string(ch), rate.PerSecond(perSecond))
		tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err)
		if !ok {
			return err
		}
		if tooMany.RetryAfter >= maxThrottleWait {
			metrics.Throttled.WithLabelValues(string(ch), "released").Inc()
			return err
		}
		metrics.Throttled.WithLabelValues(string(ch), "waited").Inc()

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(tooMany.RetryAfter):
		}
	}

	return &rate.TooManyAttemptsError{RetryAfter: maxThrottleWait}
}

// send delivers one message under its row lock, so two workers never send it twice.
// A permanent rejection fails the message. Any other failure to send leaves it
// queued and is returned as failed, for the job to retry later; err is reserved for
// the database.
func (j SendChunk) send(ctx context.Context, service *delivery.Service, compose *composer, r recipient, t *tally) (failed, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		type state struct {
			Status         models.MessageStatus
			CampaignStatus models.CampaignStatus
		}
		locked, err := db.Select[state](ctx, `select m.status, c.status as campaign_status
			from messages m join campaigns c on c.id = m.campaign_id
			where m.id = ? for update of m skip locked`, r.ID)
		if err != nil || len(locked) == 0 || locked[0].Status != models.MessageQueued {
			return err
		}
		now := date.Now(ctx).UTC()
		if locked[0].CampaignStatus == models.Cancelled {
			t.skipped++
			metrics.MessagesSent.WithLabelValues(string(r.Channel), "skipped").Inc()
			_, err := db.Exec(ctx, `update messages set status = 'skipped', error = ?, updated_at = ? where id = ?`, reasonCancelled, now, r.ID)
			return err
		}

		sendStarted := time.Now()
		providerID, sendErr := deliver(ctx, service, compose, r)
		metrics.ProviderSend.WithLabelValues(string(r.Channel)).Observe(time.Since(sendStarted).Seconds())
		if _, rejected := errors.AsType[*delivery.PermanentError](sendErr); rejected {
			t.failed++
			metrics.MessagesSent.WithLabelValues(string(r.Channel), "failed").Inc()
			_, err := db.Exec(ctx, `update messages set status = 'failed', error = ?, attempts = attempts + 1, updated_at = ? where id = ?`,
				sendErr.Error(), now, r.ID)
			return err
		}
		if sendErr != nil {
			failed = sendErr
			metrics.MessagesSent.WithLabelValues(string(r.Channel), "retry").Inc()
			_, err := db.Exec(ctx, `update messages set error = ?, attempts = attempts + 1, updated_at = ? where id = ?`, sendErr.Error(), now, r.ID)
			return err
		}

		t.sent++
		metrics.MessagesSent.WithLabelValues(string(r.Channel), "sent").Inc()
		_, err = db.Exec(ctx, `update messages set status = 'sent', provider_msg_id = ?, sent_at = ?, error = null,
				attempts = attempts + 1, updated_at = ? where id = ?`, providerID, now, now, r.ID)

		return err
	})
	if err != nil {
		return nil, err
	}

	return failed, nil
}

func deliver(ctx context.Context, service *delivery.Service, compose *composer, r recipient) (string, error) {
	if r.Channel == models.SMS {
		text, err := compose.sms(r)
		if err != nil {
			return "", err
		}
		return service.SMS.SendSMS(ctx, delivery.SMS{To: r.ToAddress, Text: text, IdempotencyKey: r.IdempotencyKey})
	}

	email, err := compose.email(r)
	if err != nil {
		return "", err
	}
	email.To, email.IdempotencyKey = r.ToAddress, r.IdempotencyKey

	return service.Email.SendEmail(ctx, email)
}

func composerFor(ctx context.Context, campaignID int64, secret string) (*composer, error) {
	contents, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", campaignID).Get(ctx)
	if err != nil {
		return nil, err
	}
	b, err := brand.Load(ctx)
	if err != nil {
		return nil, err
	}

	byID := make(map[int64]models.CampaignContent, len(contents))
	for _, c := range contents {
		byID[c.ID] = c
	}

	return &composer{contents: byID, brand: b, secret: secret}, nil
}
