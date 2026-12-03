// Package sending sends a scheduled campaign (design.md §7, Faz 4): it writes one
// message per reachable customer and channel, sends them in rate-limited chunks
// through the providers, and records what the providers report back.
package sending

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/campaigns"
	"app/models"
	"app/segment"
)

// resolveTimeout bounds the query that writes a campaign's messages; it reads the
// whole segment, unlike the preview's five seconds.
const resolveTimeout = "60s"

// Started is what starting to send found: whether the campaign is still to be
// sent, and how many messages it has.
type Started struct {
	Proceed  bool  `json:"proceed"`
	Messages int64 `json:"messages"`
}

// Start marks sending as started and writes the campaign's messages. The row lock
// serialises it with reverting to draft, which is refused once sending_started_at
// is set. It may run again: messages already written keep their idempotency key and
// are not written twice. A campaign that is no longer scheduled, such as one just
// cancelled, is not sent.
func Start(ctx context.Context, id int64) (Started, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (Started, error) {
		c, err := model.Query[models.Campaign]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil || c.Status != models.Scheduled {
			return Started{}, err
		}

		now := date.Now(ctx)
		first := c.SendingStartedAt == nil
		values := db.Values{"stage": models.StageSending, "last_error": nil}
		if first {
			values["sending_started_at"] = now
		}
		if err := model.Update(ctx, &c, values); err != nil {
			return Started{}, err
		}

		if err := writeMessages(ctx, c, now); err != nil {
			return Started{}, err
		}
		count, err := model.Query[models.Message]().WhereEq("campaign_id", id).Count(ctx)
		if err != nil {
			return Started{}, err
		}

		if first {
			if err := journal(ctx, id, "sending.started", map[string]any{"messages": count},
				fmt.Sprintf("Gönderim başladı: %d mesaj.", count)); err != nil {
				return Started{}, err
			}
		}

		return Started{Proceed: true, Messages: int64(count)}, nil
	})
}

// writeMessages queues a message for every customer the segment reaches on each of
// the plan's channels. With an A/B test, e-mail recipients are split 50/50 by a hash
// of the campaign and the customer, so the split is the same every time it runs.
func writeMessages(ctx context.Context, c models.Campaign, now time.Time) error {
	plan, ok := campaigns.PlanOf(c)
	if !ok {
		return fmt.Errorf("campaign %d has no plan", c.ID)
	}
	def, err := campaigns.DefinitionOf(ctx, c)
	if err != nil {
		return err
	}
	catalog, err := segment.Load(ctx)
	if err != nil {
		return err
	}
	compiled, err := segment.Compile(def, catalog, now)
	if err != nil {
		return err
	}
	contents, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", c.ID).Get(ctx)
	if err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "set local statement_timeout = '"+resolveTimeout+"'"); err != nil {
		return err
	}
	for _, ch := range plan.Channels {
		if !slices.Contains(compiled.Channels, ch) {
			return fmt.Errorf("the segment does not cover the %s channel", ch)
		}
		a, b := contentOf(contents, ch, models.VariantA), contentOf(contents, ch, models.VariantB)
		if a == nil {
			return fmt.Errorf("campaign %d has no %s content", c.ID, ch)
		}
		split := ch == models.Email && plan.ABTest && b != nil
		if !split {
			b = a
		}

		if err := insertMessages(ctx, c.ID, ch, a.ID, b.ID, split, compiled.Recipients(ch), now); err != nil {
			return err
		}
	}

	return nil
}

func insertMessages(ctx context.Context, campaignID int64, ch models.Channel, contentA, contentB int64, split bool, where segment.Query, now time.Time) error {
	address := "s.email"
	if ch == models.SMS {
		address = "s.phone"
	}
	variant := segment.Query{SQL: "'A'"}
	if split {
		variant = segment.Query{
			SQL:  "case when get_byte(decode(md5(concat(?::bigint, ':', s.customer_id)), 'hex'), 0) % 2 = 0 then 'A' else 'B' end",
			Args: []any{campaignID},
		}
	}

	query := fmt.Sprintf(`insert into messages
			(campaign_id, campaign_content_id, customer_id, channel, to_address, status, idempotency_key, created_at, updated_at)
		select ?::bigint, case r.variant when 'B' then ?::bigint else ?::bigint end, r.customer_id, ?::text, r.address, 'queued',
			concat(?::bigint, ':', r.customer_id, ':', ?::text, ':', r.variant), ?::timestamp, ?::timestamp
		from (
			select s.customer_id, %s as address, %s as variant
			from v_customer_segment s
			where %s
		) r
		on conflict (idempotency_key) do nothing`, address, variant.SQL, where.SQL)

	args := []any{campaignID, contentB, contentA, ch, campaignID, ch, now.UTC(), now.UTC()}
	args = append(append(args, variant.Args...), where.Args...)
	_, err := db.Exec(ctx, query, args...)

	return err
}

func contentOf(contents []models.CampaignContent, ch models.Channel, v models.Variant) *models.CampaignContent {
	for i := range contents {
		if contents[i].Channel == ch && contents[i].Variant == v {
			return &contents[i]
		}
	}

	return nil
}
