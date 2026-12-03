package analytics

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Point is what happened to a campaign's messages in one time bucket.
type Point struct {
	At        time.Time `json:"at"`
	Delivered int64     `json:"delivered"`
	Opened    int64     `json:"opened"`
	Clicked   int64     `json:"clicked"`
	Converted int64     `json:"converted"`
	Revenue   float64   `json:"revenue"`
}

// Timeline has the bucket size it counts by and a point per bucket, empty ones too.
type Timeline struct {
	BucketSeconds int64   `json:"bucket_seconds"`
	Points        []Point `json:"points"`
}

// maxPoints keeps a timeline readable: the bucket grows until the span fits.
const maxPoints = 72

var buckets = []time.Duration{
	time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, 6 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour,
}

// BucketFor picks the smallest bucket that covers span in maxPoints or fewer.
func BucketFor(span time.Duration) time.Duration {
	for _, b := range buckets {
		if span/b < maxPoints {
			return b
		}
	}

	return buckets[len(buckets)-1]
}

// CampaignTimeline counts the campaign's provider events from when sending started
// until now.
func CampaignTimeline(ctx context.Context, campaignID int64, from time.Time) (Timeline, error) {
	from = from.UTC()
	now := date.Now(ctx).UTC()
	bucket := BucketFor(now.Sub(from))
	origin := from.Truncate(bucket)

	type row struct {
		At        time.Time
		Delivered int64
		Opened    int64
		Clicked   int64
		Converted int64
		Revenue   float64
	}
	rows, err := db.Select[row](ctx, `select date_bin(?::interval, me.occurred_at, ?::timestamp) as at,
			count(*) filter (where me.type = 'delivered') as delivered,
			count(*) filter (where me.type = 'opened') as opened,
			count(*) filter (where me.type = 'clicked') as clicked,
			count(*) filter (where me.type = 'converted') as converted,
			coalesce(sum((me.payload->>'amount')::numeric) filter (where me.type = 'converted'), 0)::float8 as revenue
		from message_events me
		join messages m on m.id = me.message_id
		where m.campaign_id = ? and me.occurred_at >= ?::timestamp
		group by 1
		order by 1`, fmt.Sprintf("%d seconds", int64(bucket.Seconds())), origin, campaignID, origin)
	if err != nil {
		return Timeline{}, err
	}

	byTime := make(map[time.Time]row, len(rows))
	last := now
	for _, r := range rows {
		at := r.At.UTC()
		byTime[at] = r
		if at.After(last) {
			last = at
		}
	}

	timeline := Timeline{BucketSeconds: int64(bucket.Seconds()), Points: []Point{}}
	for at := origin; !at.After(last); at = at.Add(bucket) {
		r := byTime[at]
		timeline.Points = append(timeline.Points, Point{
			At: at, Delivered: r.Delivered, Opened: r.Opened, Clicked: r.Clicked, Converted: r.Converted, Revenue: r.Revenue,
		})
	}

	return timeline, nil
}
