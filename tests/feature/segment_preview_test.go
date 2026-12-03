package feature_test

import (
	"encoding/json"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/llm"
	"app/models"
	"app/segment"
	"app/tests"
)

// smsCustomer creates a customer in city who opted in to SMS (and, if email is true,
// to e-mail).
func smsCustomer(client *laraveltest.Client, city string, email bool) models.Customer {
	customer := client.Create(factories.Customer, func(c *models.Customer) { c.City = new(city) })
	client.Create(factories.CustomerConsent.For("customer", customer).State(factories.ConsentFor(models.SMS, models.OptIn)))
	if email {
		client.Create(factories.CustomerConsent.For("customer", customer).State(factories.ConsentFor(models.Email, models.OptIn)))
	}

	return customer
}

func event(client *laraveltest.Client, customer models.Customer, t models.EventType, category string, at time.Time) {
	client.Create(factories.CustomerEvent.For("customer", customer), func(e *models.CustomerEvent) {
		e.EventType = t
		e.Properties = db.NewJSON(map[string]any{"category": category})
		e.OccurredAt = at
	})
}

func runPreview(t *testing.T, client *laraveltest.Client, def segment.Definition) segment.Preview {
	t.Helper()
	catalog, err := segment.Load(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	preview, err := segment.Run(client.Context(), catalog, def)
	if err != nil {
		t.Fatal(err)
	}

	return preview
}

func segmentOf(match segment.Match, conditions []segment.Condition, events []segment.EventCondition, channels ...models.Channel) segment.Definition {
	if len(channels) == 0 {
		channels = []models.Channel{models.SMS}
	}

	return segment.Definition{
		Version: segment.Version, Channels: channels, Match: match,
		Conditions: conditions, Events: events,
		Exclude: segment.Exclude{NoConsent: true, FreqCapDays: 7},
	}
}

func cityIn(cities string) segment.Condition {
	return segment.Condition{Field: "city", Operator: segment.In, Value: json.RawMessage(cities)}
}

func TestPreviewMatchesCartAbandonersInTheWindow(t *testing.T) {
	client := tests.SignedIn(t)
	now := client.Now().UTC()

	abandoner := smsCustomer(client, "İstanbul", false)
	event(client, abandoner, models.AddToCart, "moda", now.AddDate(0, 0, -3))

	buyer := smsCustomer(client, "İstanbul", false)
	event(client, buyer, models.AddToCart, "moda", now.AddDate(0, 0, -3))
	event(client, buyer, models.Purchase, "moda", now.AddDate(0, 0, -2))

	longAgo := smsCustomer(client, "İstanbul", false)
	event(client, longAgo, models.AddToCart, "moda", now.AddDate(0, 0, -40))

	preview := runPreview(t, client, segmentOf(segment.All, nil, []segment.EventCondition{
		{EventType: "add_to_cart", Did: true, WithinDays: 14, MinCount: 1},
		{EventType: "purchase", Did: false, WithinDays: 14, MinCount: 1},
	}))

	if preview.TotalMatched != 1 || len(preview.Sample) != 1 || preview.Sample[0].CustomerID != abandoner.ID {
		t.Errorf("matched %d, sample %+v; want only the abandoner", preview.TotalMatched, preview.Sample)
	}
}

func TestPreviewCountsEventsWithAPropertyFilter(t *testing.T) {
	client := tests.SignedIn(t)
	now := client.Now().UTC()

	fan := smsCustomer(client, "İzmir", false)
	other := smsCustomer(client, "İzmir", false)
	for range 3 {
		event(client, fan, models.ProductView, "kozmetik", now.AddDate(0, 0, -5))
		event(client, other, models.ProductView, "spor", now.AddDate(0, 0, -5))
	}
	event(client, other, models.ProductView, "kozmetik", now.AddDate(0, 0, -5))

	preview := runPreview(t, client, segmentOf(segment.All, nil, []segment.EventCondition{{
		EventType: "product_view", Did: true, WithinDays: 30, MinCount: 3,
		Filters: []segment.Condition{{Field: "category", Operator: segment.Eq, Value: json.RawMessage(`"kozmetik"`)}},
	}}))

	if preview.TotalMatched != 1 || preview.Sample[0].CustomerID != fan.ID {
		t.Errorf("matched %d, sample %+v; want only the customer with three cosmetics views", preview.TotalMatched, preview.Sample)
	}
}

func TestPreviewCombinesConditionsWithAnyOrAll(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "İstanbul", false)
	smsCustomer(client, "Ankara", false)
	smsCustomer(client, "İzmir", false)

	conditions := []segment.Condition{
		cityIn(`["İstanbul"]`),
		cityIn(`["Ankara"]`),
	}

	if all := runPreview(t, client, segmentOf(segment.All, conditions, nil)); all.TotalMatched != 0 {
		t.Errorf("all matched %d, want 0", all.TotalMatched)
	}
	if anyOf := runPreview(t, client, segmentOf(segment.Any, conditions, nil)); anyOf.TotalMatched != 2 {
		t.Errorf("any matched %d, want 2", anyOf.TotalMatched)
	}
}

func TestPreviewSplitsTheAudienceByConsentAddressAndFrequencyCap(t *testing.T) {
	client := tests.SignedIn(t)
	now := client.Now().UTC()

	smsCustomer(client, "Ankara", true)
	smsOnly := smsCustomer(client, "Ankara", false)
	noPhone := client.Create(factories.Customer.State(factories.WithoutPhone), func(c *models.Customer) { c.City = new("Ankara") })
	client.Create(factories.CustomerConsent.For("customer", noPhone).State(factories.ConsentFor(models.SMS, models.OptIn)))
	client.Create(factories.Customer, func(c *models.Customer) { c.City = new("Ankara") })
	messaged := smsCustomer(client, "Ankara", false)
	client.Create(factories.Message.For("customer", messaged), func(m *models.Message) { m.SentAt = new(now.AddDate(0, 0, -2)) })

	preview := runPreview(t, client, segmentOf(segment.All, []segment.Condition{cityIn(`["Ankara"]`)}, nil, models.SMS, models.Email))

	want := segment.Preview{TotalMatched: 5, Reachable: 2, ExcludedNoConsent: 2, ExcludedFreqCap: 1}
	if preview.TotalMatched != want.TotalMatched || preview.Reachable != want.Reachable ||
		preview.ExcludedNoConsent != want.ExcludedNoConsent || preview.ExcludedFreqCap != want.ExcludedFreqCap {
		t.Errorf("preview = %+v, want %+v", preview, want)
	}
	if *preview.ReachableSMS != 2 || *preview.ReachableEmail != 1 {
		t.Errorf("reachable sms %d, email %d; want 2 and 1", *preview.ReachableSMS, *preview.ReachableEmail)
	}
	for _, c := range preview.Sample {
		if c.CustomerID == smsOnly.ID && (len(c.Channels) != 1 || c.Channels[0] != models.SMS) {
			t.Errorf("sms-only customer has channels %v", c.Channels)
		}
	}
}

func TestPreviewLeavesOutSuppressedAddresses(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	bounced := smsCustomer(client, "Ankara", true)
	suppress(t, client, models.SMS, *bounced.Phone)

	preview := runPreview(t, client, segmentOf(segment.All, []segment.Condition{cityIn(`["Ankara"]`)}, nil, models.SMS, models.Email))

	if preview.Reachable != 2 || *preview.ReachableSMS != 1 || *preview.ReachableEmail != 1 {
		t.Errorf("reachable %d, sms %d, email %d; want 2, 1 and 1", preview.Reachable, *preview.ReachableSMS, *preview.ReachableEmail)
	}
}

func suppress(t *testing.T, client *laraveltest.Client, ch models.Channel, address string) {
	t.Helper()
	if err := model.Create(client.Context(), &models.Suppression{Channel: ch, Address: address, Reason: models.SuppressedBounce}); err != nil {
		t.Fatal(err)
	}
}

func TestPreviewTreatsNeverOrderedCustomersWithHasOrdered(t *testing.T) {
	client := tests.SignedIn(t)
	now := client.Now().UTC()
	never := smsCustomer(client, "İzmir", false)
	lapsed := smsCustomer(client, "İzmir", false)
	client.Create(factories.CustomerEvent.For("customer", lapsed).State(factories.PurchaseOf(300, now.AddDate(0, 0, -100))))
	refreshMetrics(t, client)

	lapsedOnly := runPreview(t, client, segmentOf(segment.All, []segment.Condition{
		{Field: "days_since_last_order", Operator: segment.Gt, Value: json.RawMessage(`90`)},
	}, nil))
	neverOnly := runPreview(t, client, segmentOf(segment.All, []segment.Condition{
		{Field: "has_ordered", Operator: segment.Is, Value: json.RawMessage(`false`)},
	}, nil))

	if lapsedOnly.TotalMatched != 1 || lapsedOnly.Sample[0].CustomerID != lapsed.ID {
		t.Errorf("days_since_last_order > 90 matched %+v, want only the lapsed buyer", lapsedOnly.Sample)
	}
	if neverOnly.TotalMatched != 1 || neverOnly.Sample[0].CustomerID != never.ID {
		t.Errorf("has_ordered = false matched %+v, want only the customer who never ordered", neverOnly.Sample)
	}
}

func TestPreviewWarnsAboutAnEmptyAudience(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "İzmir", false)

	preview := runPreview(t, client, segmentOf(segment.All, []segment.Condition{
		{Field: "total_orders", Operator: segment.Gt, Value: json.RawMessage(`100`)},
	}, nil))

	if preview.TotalMatched != 0 || len(preview.Warnings) != 1 {
		t.Errorf("preview = %+v, want no match and one warning", preview)
	}
}

func TestRefreshRecordsTheReachableSize(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	def := segmentOf(segment.All, []segment.Condition{cityIn(`["Ankara"]`)}, nil)
	raw, _ := json.Marshal(def)
	var stored map[string]any
	_ = json.Unmarshal(raw, &stored)
	s := client.Create(factories.Segment, func(s *models.Segment) { s.Definition = db.NewJSON(stored) })

	if _, err := segment.Refresh(client.Context(), &s); err != nil {
		t.Fatal(err)
	}

	reloaded, err := model.Find[models.Segment](client.Context(), s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.EstimatedSize == nil || *reloaded.EstimatedSize != 1 || reloaded.ComputedAt == nil {
		t.Errorf("segment = %+v, want estimated_size 1 and computed_at set", reloaded)
	}
}

func TestGenerateSegmentCorrectsAFieldOutsideTheCatalog(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	catalog, err := segment.Load(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	wrong := segmentOf(segment.All, []segment.Condition{{Field: "income", Operator: segment.Gt, Value: json.RawMessage(`1000`)}}, nil)
	right := segmentOf(segment.All, []segment.Condition{cityIn(`["Ankara"]`)}, nil)
	fake := llm.NewFake().Reply(wrong).Reply(right)

	def, err := segment.Generate(client.Context(), service(fake), catalog, segment.GenerateInput{
		AudienceDescription: "Ankara'daki müşteriler", Channels: []models.Channel{models.SMS},
	})
	if err != nil {
		t.Fatal(err)
	}

	if def.Conditions[0].Field != "city" {
		t.Errorf("definition = %+v, want the corrected one", def)
	}
	client.AssertDatabaseHas("ai_generations", db.Values{"step": "segment", "attempt": 1, "status": "invalid", "prompt_version": "segment@v1"})
	client.AssertDatabaseHas("ai_generations", db.Values{"step": "segment", "attempt": 2, "status": "succeeded"})
}
