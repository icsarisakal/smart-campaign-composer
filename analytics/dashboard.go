package analytics

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Periods are the dashboard's choices, in days.
var Periods = []int{7, 30, 90}

// istanbul is where the marketer's days begin and end.
const istanbul = "Europe/Istanbul"

// Dashboard sums the campaigns sent in the last Days days.
type Dashboard struct {
	Days      int           `json:"days"`
	Campaigns int64         `json:"campaigns"`
	Total     Funnel        `json:"total"`
	Channels  []Funnel      `json:"channels"`
	Daily     []Day         `json:"daily"`
	Recent    []CampaignRow `json:"recent"`
}

// Day is one Istanbul day's activity: messages the providers accepted, and events.
type Day struct {
	Date      string  `json:"date"`
	Sent      int64   `json:"sent"`
	Delivered int64   `json:"delivered"`
	Clicked   int64   `json:"clicked"`
	Converted int64   `json:"converted"`
	Revenue   float64 `json:"revenue"`
}

// CampaignRow is one sent campaign's totals.
type CampaignRow struct {
	ID       int64            `json:"id"`
	Name     string           `json:"name"`
	SentAt   *time.Time       `json:"sent_at"`
	Channels []models.Channel `json:"channels"`
	Total    Funnel           `json:"total"`
}

// recentLimit is how many campaigns the dashboard lists.
const recentLimit = 20

// Overview builds the dashboard for the last days days.
func Overview(ctx context.Context, days int) (Dashboard, error) {
	now := date.Now(ctx).UTC()
	since := now.AddDate(0, 0, -days)
	d := Dashboard{Days: days}

	sent, err := model.Query[models.Campaign]().WhereEq("status", models.Sent).Where("sent_at", ">=", since).
		OrderByDesc("sent_at").Get(ctx)
	if err != nil {
		return d, err
	}
	d.Campaigns = int64(len(sent))

	inPeriod := "m.campaign_id in (select id from campaigns where status = 'sent' and sent_at >= ?::timestamp)"
	funnels, err := funnelsWhere(ctx, false, inPeriod, since)
	if err != nil {
		return d, err
	}
	d.Channels = merge(funnels)
	d.Total = total(d.Channels)

	if d.Daily, err = daily(ctx, now, days); err != nil {
		return d, err
	}
	d.Recent, err = recent(ctx, sent)

	return d, err
}

// daily counts each Istanbul day of the period, empty days included.
func daily(ctx context.Context, now time.Time, days int) ([]Day, error) {
	location, err := time.LoadLocation(istanbul)
	if err != nil {
		return nil, err
	}
	today := now.In(location)
	first := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location).AddDate(0, 0, -(days - 1))
	from := first.UTC()

	type sentRow struct {
		Day  time.Time
		Sent int64
	}
	sentRows, err := db.Select[sentRow](ctx, `select (m.sent_at at time zone 'UTC' at time zone ?)::date as day, count(*) as sent
		from messages m
		where m.sent_at >= ?::timestamp and m.provider_msg_id is not null
		group by 1`, istanbul, from)
	if err != nil {
		return nil, err
	}

	type eventRow struct {
		Day       time.Time
		Delivered int64
		Clicked   int64
		Converted int64
		Revenue   float64
	}
	eventRows, err := db.Select[eventRow](ctx, `select (me.occurred_at at time zone 'UTC' at time zone ?)::date as day,
			count(*) filter (where me.type = 'delivered') as delivered,
			count(*) filter (where me.type = 'clicked') as clicked,
			count(*) filter (where me.type = 'converted') as converted,
			coalesce(sum((me.payload->>'amount')::numeric) filter (where me.type = 'converted'), 0)::float8 as revenue
		from message_events me
		where me.occurred_at >= ?::timestamp
		group by 1`, istanbul, from)
	if err != nil {
		return nil, err
	}

	byDate := map[string]*Day{}
	series := make([]Day, days)
	for i := range series {
		series[i].Date = first.AddDate(0, 0, i).Format(time.DateOnly)
		byDate[series[i].Date] = &series[i]
	}
	for _, r := range sentRows {
		if day, ok := byDate[r.Day.Format(time.DateOnly)]; ok {
			day.Sent = r.Sent
		}
	}
	for _, r := range eventRows {
		if day, ok := byDate[r.Day.Format(time.DateOnly)]; ok {
			day.Delivered, day.Clicked, day.Converted, day.Revenue = r.Delivered, r.Clicked, r.Converted, r.Revenue
		}
	}

	return series, nil
}

// recent totals the latest sent campaigns.
func recent(ctx context.Context, sent []models.Campaign) ([]CampaignRow, error) {
	if len(sent) > recentLimit {
		sent = sent[:recentLimit]
	}
	ids := make([]int64, 0, len(sent))
	for _, c := range sent {
		ids = append(ids, c.ID)
	}

	totals, err := count(ctx, grouping{campaign: true}, "m.campaign_id = any(?)", ids)
	if err != nil {
		return nil, err
	}
	byID := map[int64]Funnel{}
	for _, t := range totals {
		byID[t.CampaignID] = t.Funnel
	}

	rows := make([]CampaignRow, 0, len(sent))
	for _, c := range sent {
		rows = append(rows, CampaignRow{ID: c.ID, Name: c.Name, SentAt: c.SentAt, Channels: c.Channels.V, Total: byID[c.ID]})
	}

	return rows, nil
}
