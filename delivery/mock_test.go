package delivery

import (
	"context"
	"errors"
	"testing"
)

func TestTheMockReturnsTheFirstIDForARepeatedKey(t *testing.T) {
	m := &Mock{}

	first, err := m.SendSMS(context.Background(), SMS{To: "+905000000001", Text: "Merhaba", IdempotencyKey: "1:2:sms:A"})
	if err != nil {
		t.Fatal(err)
	}
	again, err := m.SendSMS(context.Background(), SMS{To: "+905000000001", Text: "Merhaba", IdempotencyKey: "1:2:sms:A"})
	if err != nil || again != first {
		t.Errorf("second send = %q, %v; want %q", again, err, first)
	}
	other, _ := m.SendEmail(context.Background(), Email{To: "a@example.com", IdempotencyKey: "1:3:email:A"})
	if other == first {
		t.Error("another key got the same ID")
	}
}

func TestTheMockRejectsAtItsErrorRates(t *testing.T) {
	_, err := (&Mock{PermanentErrorRate: 1}).SendSMS(context.Background(), SMS{IdempotencyKey: "a"})
	if _, ok := errors.AsType[*PermanentError](err); !ok {
		t.Errorf("err = %v, want a PermanentError", err)
	}

	_, err = (&Mock{TransientErrorRate: 1}).SendEmail(context.Background(), Email{IdempotencyKey: "b"})
	if _, ok := errors.AsType[*TransientError](err); !ok {
		t.Errorf("err = %v, want a TransientError", err)
	}
}
