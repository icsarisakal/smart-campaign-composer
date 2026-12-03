// Package analytics counts what campaigns achieved, from their messages and the
// events the providers reported: a funnel per channel and variant, an A/B comparison,
// a timeline, and the dashboard's totals. Nothing is precomputed; every page load
// reads the current data (design.md §3, Analitik).
package analytics

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/models"
)

// Funnel counts a group of messages. Sent is what the provider accepted; the
// engagement steps count distinct messages with at least one such event.
type Funnel struct {
	Channel      models.Channel `json:"channel,omitempty"`
	Variant      models.Variant `json:"variant,omitempty"`
	Messages     int64          `json:"messages"`
	Sent         int64          `json:"sent"`
	Delivered    int64          `json:"delivered"`
	Failed       int64          `json:"failed"`
	Skipped      int64          `json:"skipped"`
	Opened       int64          `json:"opened"`
	Clicked      int64          `json:"clicked"`
	Converted    int64          `json:"converted"`
	Unsubscribed int64          `json:"unsubscribed"`
	Revenue      float64        `json:"revenue"`
	Rates        Rates          `json:"rates"`
}

// Rates are shares from 0 to 1. Delivery is over sent messages, the others over
// delivered ones. Open is only for e-mail: SMS has no opens, and a total's open rate
// is its e-mail's.
type Rates struct {
	Delivery    float64  `json:"delivery"`
	Open        *float64 `json:"open"`
	Click       float64  `json:"click"`
	Conversion  float64  `json:"conversion"`
	Unsubscribe float64  `json:"unsubscribe"`
}

func (f *Funnel) add(o Funnel) {
	f.Messages += o.Messages
	f.Sent += o.Sent
	f.Delivered += o.Delivered
	f.Failed += o.Failed
	f.Skipped += o.Skipped
	f.Opened += o.Opened
	f.Clicked += o.Clicked
	f.Converted += o.Converted
	f.Unsubscribed += o.Unsubscribed
	f.Revenue += o.Revenue
}

func (f *Funnel) rate() {
	f.Rates = Rates{
		Delivery:    share(f.Delivered, f.Sent),
		Click:       share(f.Clicked, f.Delivered),
		Conversion:  share(f.Converted, f.Delivered),
		Unsubscribe: share(f.Unsubscribed, f.Delivered),
	}
	if f.Channel == models.Email {
		f.Rates.Open = new(share(f.Opened, f.Delivered))
	}
}

func share(part, whole int64) float64 {
	if whole == 0 {
		return 0
	}

	return float64(part) / float64(whole)
}

// Report is one campaign's results.
type Report struct {
	// Funnels has a row per channel and variant.
	Funnels []Funnel `json:"funnels"`
	// Channels merges the variants of each channel.
	Channels []Funnel `json:"channels"`
	Total    Funnel   `json:"total"`
	// ABTest compares the e-mail variants; nil without an A/B test.
	ABTest *ABTest `json:"ab_test"`
}

// CampaignReport counts the campaign's messages by channel and variant.
func CampaignReport(ctx context.Context, campaignID int64) (Report, error) {
	funnels, err := funnelsWhere(ctx, true, "m.campaign_id = ?", campaignID)
	if err != nil {
		return Report{}, err
	}

	report := Report{Funnels: funnels, Channels: merge(funnels)}
	report.Total = total(report.Channels)
	report.ABTest = compareVariants(funnels)

	return report, nil
}

// Benchmark sums, per channel, the campaigns other than campaignID that were sent
// since since, and returns how many there were.
func Benchmark(ctx context.Context, campaignID int64, since time.Time) ([]Funnel, int64, error) {
	campaigns, err := db.SelectOne[int64](ctx, `select count(*) from campaigns
		where status = 'sent' and id <> ? and sent_at >= ?::timestamp`, campaignID, since.UTC())
	if err != nil || campaigns == 0 {
		return nil, 0, err
	}

	funnels, err := funnelsWhere(ctx, false, `m.campaign_id in (
			select id from campaigns where status = 'sent' and id <> ? and sent_at >= ?::timestamp)`, campaignID, since.UTC())

	return merge(funnels), campaigns, err
}

// merge sums each channel's variants.
func merge(funnels []Funnel) []Funnel {
	var channels []Funnel
	for _, f := range funnels {
		i := slices.IndexFunc(channels, func(c Funnel) bool { return c.Channel == f.Channel })
		if i < 0 {
			channels = append(channels, Funnel{Channel: f.Channel})
			i = len(channels) - 1
		}
		channels[i].add(f)
	}
	for i := range channels {
		channels[i].rate()
	}

	return channels
}

// total sums channels, keeping the e-mail open rate.
func total(channels []Funnel) Funnel {
	var t Funnel
	for _, c := range channels {
		t.add(c)
	}
	t.rate()
	for _, c := range channels {
		if c.Channel == models.Email {
			t.Rates.Open = c.Rates.Open
		}
	}

	return t
}

// funnelsWhere counts the messages matching where, by channel and, when byVariant
// is set, by the variant of their content. where is written by this package, never
// from input; its values are bound.
func funnelsWhere(ctx context.Context, byVariant bool, where string, args ...any) ([]Funnel, error) {
	grouped, err := count(ctx, grouping{channel: true, variant: byVariant}, where, args...)
	funnels := make([]Funnel, 0, len(grouped))
	for _, g := range grouped {
		funnels = append(funnels, g.Funnel)
	}

	return funnels, err
}

// grouping says what count splits the messages by.
type grouping struct {
	channel, variant, campaign bool
}

type counted struct {
	CampaignID int64
	Funnel
}

// count counts the messages matching where, split as g says.
func count(ctx context.Context, g grouping, where string, args ...any) ([]counted, error) {
	channel, variant, campaign := "''", "''", "0::bigint"
	var groups, order []string
	if g.campaign {
		campaign = "m.campaign_id"
		groups, order = append(groups, campaign), append(order, campaign+" desc")
	}
	if g.channel {
		channel = "m.channel"
		groups, order = append(groups, channel), append(order, channel+" desc")
	}
	if g.variant {
		variant = "cc.variant"
		groups, order = append(groups, variant), append(order, variant)
	}
	groupBy := ""
	if len(groups) > 0 {
		groupBy = "group by " + strings.Join(groups, ", ") + " order by " + strings.Join(order, ", ")
	}

	type row struct {
		CampaignID   int64
		Channel      models.Channel
		Variant      models.Variant
		Messages     int64
		Sent         int64
		Delivered    int64
		Failed       int64
		Skipped      int64
		Opened       int64
		Clicked      int64
		Converted    int64
		Unsubscribed int64
		Revenue      float64
	}
	rows, err := db.Select[row](ctx, fmt.Sprintf(`select %s as campaign_id, %s as channel, %s as variant,
			count(*) as messages,
			count(*) filter (where m.provider_msg_id is not null) as sent,
			count(*) filter (where e.delivered) as delivered,
			count(*) filter (where m.status = 'failed') as failed,
			count(*) filter (where m.status = 'skipped') as skipped,
			count(*) filter (where e.opened) as opened,
			count(*) filter (where e.clicked) as clicked,
			count(*) filter (where e.converted) as converted,
			count(*) filter (where e.unsubscribed) as unsubscribed,
			coalesce(sum(e.revenue), 0)::float8 as revenue
		from messages m
		join campaign_contents cc on cc.id = m.campaign_content_id
		left join lateral (
			select
				bool_or(me.type = 'delivered') as delivered,
				bool_or(me.type = 'opened') as opened,
				bool_or(me.type = 'clicked') as clicked,
				bool_or(me.type = 'converted') as converted,
				bool_or(me.type = 'unsubscribed') as unsubscribed,
				sum((me.payload->>'amount')::numeric) filter (where me.type = 'converted') as revenue
			from message_events me where me.message_id = m.id
		) e on true
		where %s
		%s`, campaign, channel, variant, where, groupBy), args...)
	if err != nil {
		return nil, err
	}

	result := make([]counted, 0, len(rows))
	for _, r := range rows {
		f := Funnel{
			Channel: r.Channel, Variant: r.Variant, Messages: r.Messages, Sent: r.Sent, Delivered: r.Delivered,
			Failed: r.Failed, Skipped: r.Skipped, Opened: r.Opened, Clicked: r.Clicked, Converted: r.Converted,
			Unsubscribed: r.Unsubscribed, Revenue: r.Revenue,
		}
		f.rate()
		result = append(result, counted{CampaignID: r.CampaignID, Funnel: f})
	}

	return result, nil
}
