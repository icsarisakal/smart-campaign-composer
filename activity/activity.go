// Package activity keeps each campaign's timeline (design.md §8). Lines are buffered
// in the process and written in batches by a tick, so logging never slows a request
// or a job; a line can be lost if the process dies before the next flush, which the
// timeline can afford and the audit log cannot.
package activity

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// Entry is one timeline line.
type Entry struct {
	CampaignID int64
	Type       string
	Message    string
	Properties map[string]any
	Actor      models.Actor
	At         time.Time
}

// maxBuffered caps what a process keeps when the database will not take it; the
// oldest lines go first.
const maxBuffered = 10_000

// Buffer holds lines until the next flush. It is safe for concurrent use.
type Buffer struct {
	mu      sync.Mutex
	entries []Entry
}

// From returns the application's buffer. The application's services expose it
// through ActivityBuffer, so this package needs no import of them.
func From(ctx context.Context) *Buffer {
	return laravel.ServicesOf[interface{ ActivityBuffer() *Buffer }](ctx).ActivityBuffer()
}

// Log adds a line to the campaign's timeline. In the server and the queue workers
// it waits for the next flush; anywhere else, such as a one-off command or a test,
// no tick runs, so it is written at once.
func Log(ctx context.Context, campaignID int64, actor models.Actor, typ, message string, properties map[string]any) {
	e := Entry{CampaignID: campaignID, Type: typ, Message: message, Properties: properties, Actor: actor, At: date.Now(ctx).UTC()}
	if _, ticking := laravel.CurrentHost(ctx); ticking {
		From(ctx).Add(e)
		return
	}
	if err := write(ctx, []Entry{e}); err != nil {
		slog.ErrorContext(ctx, "activity line not written", "campaign_id", campaignID, "type", typ, "error", err)
	}
}

// Add buffers e for the next flush.
func (b *Buffer) Add(e Entry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries = append(b.entries, e)
	if over := len(b.entries) - maxBuffered; over > 0 {
		b.entries = b.entries[over:]
	}
}

// Flush writes the buffered lines in one insert. Lines it could not write go back to
// the front of the buffer for the next flush.
func (b *Buffer) Flush(ctx context.Context) error {
	b.mu.Lock()
	pending := b.entries
	b.entries = nil
	b.mu.Unlock()
	if len(pending) == 0 {
		return nil
	}

	err := write(ctx, pending)
	if err != nil {
		b.mu.Lock()
		b.entries = append(pending, b.entries...)
		b.mu.Unlock()
	}

	return err
}

// Flush is the tick that writes the process's buffer.
func Flush(ctx context.Context) error {
	return From(ctx).Flush(ctx)
}

func write(ctx context.Context, entries []Entry) error {
	rows := make([]string, 0, len(entries))
	args := make([]any, 0, len(entries)*6)
	for _, e := range entries {
		properties := e.Properties
		if properties == nil {
			properties = map[string]any{}
		}
		encoded, err := json.Marshal(properties)
		if err != nil {
			return err
		}
		rows = append(rows, "(?, ?, ?, ?::jsonb, ?, ?::timestamp)")
		args = append(args, e.CampaignID, e.Type, e.Message, string(encoded), e.Actor, e.At)
	}

	_, err := db.Exec(ctx, `insert into activity_logs (campaign_id, type, message, properties, actor, created_at) values `+
		strings.Join(rows, ", "), args...)

	return err
}
