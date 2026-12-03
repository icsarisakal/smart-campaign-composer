package sending

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/delivery"
	"app/models"
)

// Recorded is what became of a provider's event.
type Recorded int

const (
	// EventRecorded is a new event, saved with its effect on the message.
	EventRecorded Recorded = iota
	// EventDuplicate is an event the provider sent before; nothing changes.
	EventDuplicate
	// EventUnknownMessage names a message the application has no record of.
	EventUnknownMessage
)

// Record saves a provider's event about one of its messages and applies it: a
// delivery or failure moves the message's status, a permanent failure suppresses
// the address, and an unsubscribe withdraws the customer's consent on that channel.
// The provider's event ID makes a repeated webhook a no-op.
func Record(ctx context.Context, ch models.Channel, e delivery.Event) (Recorded, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (Recorded, error) {
		m, err := model.Query[models.Message]().
			WhereEq("provider_msg_id", e.ProviderMessageID).WhereEq("channel", ch).
			LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return EventUnknownMessage, nil
		}
		if err != nil {
			return 0, err
		}

		now := date.Now(ctx).UTC()
		occurred := e.OccurredAt
		if occurred.IsZero() {
			occurred = now
		}
		payload, err := json.Marshal(e.Data)
		if err != nil || e.Data == nil {
			payload = []byte("{}")
		}
		inserted, err := db.Exec(ctx, `insert into message_events (message_id, type, payload, provider_event_id, occurred_at, created_at)
			values (?, ?, ?::jsonb, ?, ?::timestamp, ?::timestamp)
			on conflict (provider_event_id) do nothing`,
			m.ID, e.Event, string(payload), e.ProviderEventID, occurred.UTC(), now)
		if err != nil {
			return 0, err
		}
		if n, err := inserted.RowsAffected(); err != nil || n == 0 {
			return EventDuplicate, err
		}

		return EventRecorded, apply(ctx, m, e, now)
	})
}

func apply(ctx context.Context, m models.Message, e delivery.Event, now time.Time) error {
	switch e.Event {
	case models.EventDelivered:
		_, err := db.Exec(ctx, `update messages set status = 'delivered', updated_at = ? where id = ? and status = 'sent'`, now, m.ID)
		return err

	case models.EventFailed:
		reason, _ := e.Data["reason"].(string)
		if reason == "" {
			reason = "the provider could not deliver the message"
		}
		if _, err := db.Exec(ctx, `update messages set status = 'failed', error = ?, updated_at = ?
			where id = ? and status in ('sent', 'delivered')`, reason, now, m.ID); err != nil {
			return err
		}
		if permanent, _ := e.Data["permanent"].(bool); permanent {
			var id int64
			err := db.SelectOneInto(ctx, &id, `insert into suppressions (channel, address, reason, created_at) values (?, ?, 'bounce', ?)
				on conflict (channel, address) do update set reason = suppressions.reason
				returning id`, m.Channel, m.ToAddress, now)
			if err != nil {
				return err
			}
			// The address itself stays out of the audit log; the message leads to it.
			return audit.Record(ctx, audit.Entry{
				EntityType: audit.Suppression, EntityID: id, Action: "added", Actor: models.BySystem,
				Diff: map[string]any{"channel": m.Channel, "reason": models.SuppressedBounce, "message_id": m.ID},
			})
		}

	case models.EventUnsubscribed:
		_, err := db.Exec(ctx, `insert into customer_consents (customer_id, channel, status, source, created_at, updated_at)
			values (?, ?, 'opt_out', 'form', ?, ?)
			on conflict (customer_id, channel) do update set status = 'opt_out', source = 'form', iys_ref = null, updated_at = excluded.updated_at`,
			m.CustomerID, m.Channel, now, now)
		if err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			EntityType: audit.Customer, EntityID: m.CustomerID, Action: "consent.withdrawn", Actor: models.BySystem,
			Diff: map[string]any{"channel": m.Channel, "status": models.OptOut, "source": models.FromForm, "message_id": m.ID},
		})
	}

	return nil
}

// Known reports whether t is an event the application records.
func Known(t models.MessageEventType) bool {
	switch t {
	case models.EventDelivered, models.EventOpened, models.EventClicked,
		models.EventConverted, models.EventUnsubscribed, models.EventFailed:
		return true
	}

	return false
}
