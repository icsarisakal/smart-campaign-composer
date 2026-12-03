package delivery

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
	"go.laravel.com/queue"

	"app/models"
)

// ScheduledEvent is an event the mock reports AfterMS after the one before it.
type ScheduledEvent struct {
	Event   models.MessageEventType `json:"event"`
	AfterMS int64                   `json:"after_ms"`
	Data    map[string]any          `json:"data,omitempty"`
}

// SimulateEvents posts the mock provider's events for one message to the
// application's webhook, signed as a real provider would, one event per run. It
// queues itself again for the next event, so each arrives at its own time.
type SimulateEvents struct {
	Channel           models.Channel   `json:"channel"`
	ProviderMessageID string           `json:"provider_message_id"`
	WebhookURL        string           `json:"webhook_url"`
	Events            []ScheduledEvent `json:"events"`
}

func (SimulateEvents) JobName() string { return "delivery.simulate_events" }

func (SimulateEvents) JobOptions() queue.Options {
	return queue.Options{Tries: 5, Backoff: []time.Duration{5 * time.Second, 15 * time.Second, time.Minute}}
}

func (j SimulateEvents) Handle(ctx context.Context) error {
	if len(j.Events) == 0 {
		return nil
	}

	next := j.Events[0]
	body, err := json.Marshal(Event{
		ProviderEventID:   j.ProviderMessageID + ":" + string(next.Event),
		ProviderMessageID: j.ProviderMessageID,
		Event:             next.Event,
		OccurredAt:        date.Now(ctx).UTC(),
		Data:              next.Data,
	})
	if err != nil {
		return err
	}

	res, err := httpclient.Header(SignatureHeader, Sign(From(ctx).WebhookSecret, body)).
		Body(body, "application/json").
		Timeout(10*time.Second).
		Post(ctx, strings.TrimRight(j.WebhookURL, "/")+"/api/webhooks/"+string(j.Channel))
	if err != nil {
		return err
	}
	if !res.Successful() {
		return fmt.Errorf("the %s webhook answered %d for %s", j.Channel, res.Status, j.ProviderMessageID)
	}

	rest := j.Events[1:]
	if len(rest) == 0 {
		return nil
	}
	j.Events = rest
	_, err = queue.Delay(time.Duration(rest[0].AfterMS)*time.Millisecond).Dispatch(ctx, j)

	return err
}

// plan decides, when a message is sent, everything its provider will report about
// it. roll returns a number in [0, 1). Each step is conditional on the one it
// follows (a click on a delivery or an open, a conversion on a click), with the
// odds that make the overall rates come out as given.
func plan(ch models.Channel, rates EventRates, roll func() float64) []ScheduledEvent {
	between := func(from, to int64) int64 { return from + int64(roll()*float64(to-from)) }
	type timed struct {
		at    int64
		event ScheduledEvent
	}

	delivered := between(2_000, 8_000)
	if roll() >= rates.Delivered {
		return []ScheduledEvent{{Event: models.EventFailed, AfterMS: delivered, Data: failure(ch, roll() < 0.7)}}
	}
	events := []timed{{delivered, ScheduledEvent{Event: models.EventDelivered}}}

	engaged, parent := delivered, rates.Delivered
	if ch == models.Email {
		if roll() < chance(rates.Opened, parent) {
			engaged += between(10_000, 90_000)
			parent = rates.Opened
			events = append(events, timed{engaged, ScheduledEvent{Event: models.EventOpened}})
		} else {
			engaged = -1
		}
	}
	if engaged >= 0 && roll() < chance(rates.Clicked, parent) {
		clicked := engaged + between(5_000, 60_000)
		events = append(events, timed{clicked, ScheduledEvent{Event: models.EventClicked}})
		if roll() < chance(rates.Converted, rates.Clicked) {
			amount := math.Round((150+roll()*2_350)*100) / 100
			events = append(events, timed{clicked + between(30_000, 180_000), ScheduledEvent{
				Event: models.EventConverted, Data: map[string]any{"amount": amount, "currency": "TRY"},
			}})
		}
	}
	if roll() < chance(rates.Unsubscribed, rates.Delivered) {
		events = append(events, timed{delivered + between(10_000, 120_000), ScheduledEvent{Event: models.EventUnsubscribed}})
	}

	slices.SortStableFunc(events, func(a, b timed) int { return cmp.Compare(a.at, b.at) })
	scheduled := make([]ScheduledEvent, len(events))
	previous := int64(0)
	for i, e := range events {
		e.event.AfterMS = e.at - previous
		previous = e.at
		scheduled[i] = e.event
	}

	return scheduled
}

func chance(rate, parent float64) float64 {
	if parent <= 0 {
		return 0
	}

	return min(rate/parent, 1)
}

func failure(ch models.Channel, permanent bool) map[string]any {
	switch {
	case ch == models.Email && permanent:
		return map[string]any{"reason": "mailbox does not exist", "bounce": "hard", "permanent": true}
	case ch == models.Email:
		return map[string]any{"reason": "mailbox full", "bounce": "soft", "permanent": false}
	case permanent:
		return map[string]any{"reason": "number not in service", "permanent": true}
	}

	return map[string]any{"reason": "handset unreachable", "permanent": false}
}
