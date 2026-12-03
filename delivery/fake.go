package delivery

import (
	"context"
	"fmt"
	"sync"

	"app/models"
)

// Fake records what tests send. FailFor scripts the provider's answers for an
// address; once they run out, sends to it succeed.
type Fake struct {
	mu       sync.Mutex
	SMS      []SMS
	Emails   []Email
	failures map[string][]error
	ids      map[string]string
}

func NewFake() *Fake {
	return &Fake{failures: map[string][]error{}, ids: map[string]string{}}
}

// FailFor makes the next sends to address fail with errs, in order.
func (f *Fake) FailFor(address string, errs ...error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failures[address] = append(f.failures[address], errs...)
}

func (f *Fake) SendSMS(_ context.Context, m SMS) (string, error) {
	return f.send(models.SMS, m.To, m.IdempotencyKey, func() { f.SMS = append(f.SMS, m) })
}

func (f *Fake) SendEmail(_ context.Context, m Email) (string, error) {
	return f.send(models.Email, m.To, m.IdempotencyKey, func() { f.Emails = append(f.Emails, m) })
}

func (f *Fake) send(ch models.Channel, to, key string, record func()) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if id, ok := f.ids[key]; ok {
		return id, nil
	}
	if errs := f.failures[to]; len(errs) > 0 {
		f.failures[to] = errs[1:]
		return "", errs[0]
	}

	record()
	id := fmt.Sprintf("fake-%s-%d", ch, len(f.ids)+1)
	f.ids[key] = id

	return id, nil
}

// Sent is how many messages the fake has accepted on every channel.
func (f *Fake) Sent() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return len(f.ids)
}
