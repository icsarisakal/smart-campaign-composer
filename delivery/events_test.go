package delivery

import (
	"slices"
	"testing"

	"app/models"
)

func TestVerifyAcceptsOnlyTheBodysSignature(t *testing.T) {
	body := []byte(`{"event":"delivered"}`)

	if !Verify("s3cret", body, Sign("s3cret", body)) {
		t.Error("the body's own signature did not verify")
	}
	if Verify("s3cret", []byte(`{"event":"failed"}`), Sign("s3cret", body)) {
		t.Error("another body verified")
	}
	if Verify("", body, Sign("", body)) {
		t.Error("an empty secret verified")
	}
}

func TestParseRatesOverridesTheDefaults(t *testing.T) {
	rates, err := ParseRates("delivered=0.9, clicked=0.1", DefaultSMSRates)
	if err != nil || rates.Delivered != 0.9 || rates.Clicked != 0.1 || rates.Converted != DefaultSMSRates.Converted {
		t.Errorf("rates = %+v, %v", rates, err)
	}
	if _, err := ParseRates("bounced=0.1", DefaultSMSRates); err == nil {
		t.Error("an unknown event parsed")
	}
	if _, err := ParseRates("delivered=2", DefaultSMSRates); err == nil {
		t.Error("a rate above 1 parsed")
	}
}

// rolls returns values in turn, starting over when they run out.
func rolls(values []float64) func() float64 {
	i := 0
	return func() float64 {
		v := values[i%len(values)]
		i++
		return v
	}
}

func TestPlanOrdersEveryEventOfAnEngagedEmail(t *testing.T) {
	all := EventRates{Delivered: 1, Opened: 1, Clicked: 1, Converted: 1, Unsubscribed: 1}

	events := plan(models.Email, all, rolls([]float64{0}))

	var types []models.MessageEventType
	for _, e := range events {
		types = append(types, e.Event)
		if e.AfterMS < 0 {
			t.Errorf("%s comes %d ms before the event it follows", e.Event, e.AfterMS)
		}
	}
	want := []models.MessageEventType{models.EventDelivered, models.EventOpened, models.EventUnsubscribed, models.EventClicked, models.EventConverted}
	if !slices.Equal(types, want) {
		t.Fatalf("events = %v, want %v", types, want)
	}
	if events[len(events)-1].Data["amount"] != 150.0 {
		t.Errorf("conversion data = %v", events[len(events)-1].Data)
	}
}

func TestPlanReportsAFailureInsteadOfADelivery(t *testing.T) {
	events := plan(models.Email, EventRates{}, rolls([]float64{0.5, 0.1}))

	if len(events) != 1 || events[0].Event != models.EventFailed || events[0].Data["permanent"] != true {
		t.Errorf("events = %+v, want one permanent failure", events)
	}
}
