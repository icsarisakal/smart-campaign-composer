package seeders

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"os"
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/segment"
)

const defaultCustomerCount = 20_000

// customers seeds fake customers with consents and a year of behaviour events. Each
// customer follows a persona, so natural-language segments such as "cart abandoners of
// the last two weeks" or "loyal high spenders" find real matches. A fixed faker seed
// makes every run produce the same data. A database that already has customers is
// left alone, so `migrate --seed` can run on every start (make fresh seeds again).
func customers(ctx context.Context) error {
	seeded, err := model.Query[models.Customer]().Exists(ctx)
	if err != nil || seeded {
		if seeded {
			slog.InfoContext(ctx, "Customers already seeded; skipping the customers seeder.")
		}
		return err
	}

	count, err := customerCount()
	if err != nil {
		return err
	}

	base := factory.FakerOf(ctx)
	fake := &factory.Faker{Hasher: base.Hasher, Clock: base.Clock, Seed: 42}
	ctx = factory.WithFaker(ctx, fake)
	now := fake.Now().UTC()

	profiles := make([]profile, count)
	err = factories.Customer.Sequence(func(fake *factory.Faker, c *models.Customer, i int) {
		p := newProfile(fake, now)
		profiles[i] = p

		c.ExternalID = fmt.Sprintf("CUST-%06d", i+1)
		c.CreatedAt = p.signedUpAt
		c.UpdatedAt = p.signedUpAt
		if fake.Boolean(4) {
			c.Email = nil
		}
		if fake.Boolean(3) {
			c.Phone = nil
		}
	}).InsertMany(ctx, count)
	if err != nil {
		return err
	}

	ids, err := customerIDs(ctx)
	if err != nil {
		return err
	}

	const batch = 1_000
	for start := 0; start < count; start += batch {
		end := min(start+batch, count)

		var consents []models.CustomerConsent
		var events []models.CustomerEvent
		for i := start; i < end; i++ {
			id, ok := ids[fmt.Sprintf("CUST-%06d", i+1)]
			if !ok {
				return fmt.Errorf("seeded customer %d not found; seed an empty database with make fresh", i+1)
			}
			consents = append(consents, consentsFor(fake, id, profiles[i], now)...)
			events = append(events, eventsFor(fake, id, profiles[i], now)...)
		}

		if err := model.InsertMany(ctx, consents); err != nil {
			return err
		}
		if err := model.InsertMany(ctx, events); err != nil {
			return err
		}
	}

	return actions.RefreshCustomerMetrics(ctx)
}

func customerCount() (int, error) {
	value, ok := os.LookupEnv("SEED_CUSTOMERS")
	if !ok || value == "" {
		return defaultCustomerCount, nil
	}

	count, err := strconv.Atoi(value)
	if err != nil || count < 1 {
		return 0, fmt.Errorf("SEED_CUSTOMERS must be a positive number, got %q", value)
	}

	return count, nil
}

func customerIDs(ctx context.Context) (map[string]int64, error) {
	type row struct {
		ID         int64
		ExternalID string
	}

	rows, err := db.Select[row](ctx, "select id, external_id from customers")
	if err != nil {
		return nil, err
	}

	ids := make(map[string]int64, len(rows))
	for _, r := range rows {
		ids[r.ExternalID] = r.ID
	}

	return ids, nil
}

type persona string

const (
	loyal         persona = "loyal"
	bargainHunter persona = "bargain_hunter"
	cartAbandoner persona = "cart_abandoner"
	dormant       persona = "dormant"
	newcomer      persona = "newcomer"
	casual        persona = "casual"
)

// behaviour shapes a persona's events: how many sessions, how likely a session ends in
// the cart and then in a purchase, and the order amount range in TRY.
type behaviour struct {
	share              int
	minSessions        int
	maxSessions        int
	cartPercent        int
	buyPercent         int
	minAmount          int
	maxAmount          int
	quietDaysAtTheEnd  int
	maxAccountAgeDays  int
	minAccountAgeDays  int
	recentCartSessions int
}

var behaviours = map[persona]behaviour{
	loyal:         {share: 15, minSessions: 10, maxSessions: 16, cartPercent: 55, buyPercent: 75, minAmount: 400, maxAmount: 3_000, minAccountAgeDays: 120, maxAccountAgeDays: 730},
	bargainHunter: {share: 20, minSessions: 8, maxSessions: 14, cartPercent: 35, buyPercent: 40, minAmount: 80, maxAmount: 600, minAccountAgeDays: 60, maxAccountAgeDays: 730},
	cartAbandoner: {share: 15, minSessions: 3, maxSessions: 6, cartPercent: 30, buyPercent: 35, minAmount: 150, maxAmount: 1_500, quietDaysAtTheEnd: 14, minAccountAgeDays: 60, maxAccountAgeDays: 730, recentCartSessions: 2},
	dormant:       {share: 20, minSessions: 2, maxSessions: 6, cartPercent: 30, buyPercent: 50, minAmount: 150, maxAmount: 1_200, quietDaysAtTheEnd: 90, minAccountAgeDays: 150, maxAccountAgeDays: 730},
	newcomer:      {share: 10, minSessions: 1, maxSessions: 4, cartPercent: 30, buyPercent: 25, minAmount: 100, maxAmount: 900, minAccountAgeDays: 1, maxAccountAgeDays: 30},
	casual:        {share: 20, minSessions: 3, maxSessions: 8, cartPercent: 25, buyPercent: 40, minAmount: 100, maxAmount: 1_500, minAccountAgeDays: 30, maxAccountAgeDays: 730},
}

var personas = []persona{loyal, bargainHunter, cartAbandoner, dormant, newcomer, casual}

type profile struct {
	persona          persona
	signedUpAt       time.Time
	favoriteCategory string
}

func newProfile(fake *factory.Faker, now time.Time) profile {
	p := pickPersona(fake)
	b := behaviours[p]
	ageDays := fake.Number(b.minAccountAgeDays, b.maxAccountAgeDays)

	return profile{
		persona:          p,
		signedUpAt:       now.Add(-time.Duration(ageDays)*24*time.Hour + time.Duration(fake.Number(0, 86_399))*time.Second),
		favoriteCategory: fake.Pick(segment.Categories...),
	}
}

func pickPersona(fake *factory.Faker) persona {
	n := fake.Number(1, 100)
	for _, p := range personas {
		n -= behaviours[p].share
		if n <= 0 {
			return p
		}
	}

	return casual
}

var searchTerms = map[string][]string{
	"elektronik": {"kulaklık", "akıllı saat", "şarj aleti", "laptop çantası"},
	"moda":       {"kışlık mont", "spor ayakkabı", "elbise", "deri çanta"},
	"ev-yasam":   {"nevresim takımı", "kahve makinesi", "tencere seti", "aydınlatma"},
	"kozmetik":   {"güneş kremi", "parfüm", "nemlendirici", "şampuan"},
	"spor":       {"yoga matı", "koşu bandı", "dambıl", "termos"},
	"kitap":      {"roman", "çocuk kitabı", "kişisel gelişim", "polisiye"},
}

func eventsFor(fake *factory.Faker, customerID int64, p profile, now time.Time) []models.CustomerEvent {
	b := behaviours[p.persona]
	activeUntil := now.Add(-time.Duration(b.quietDaysAtTheEnd) * 24 * time.Hour)
	activeFrom := p.signedUpAt
	if yearAgo := now.AddDate(-1, 0, 0); activeFrom.Before(yearAgo) {
		activeFrom = yearAgo
	}
	if !activeUntil.After(activeFrom) {
		activeUntil = activeFrom.Add(time.Hour)
	}

	var events []models.CustomerEvent
	for range fake.Number(b.minSessions, b.maxSessions) {
		at := fake.Between(activeFrom, activeUntil)
		events = append(events, session(fake, customerID, p, at, b.cartPercent, b.buyPercent)...)
	}

	recentFrom := now.Add(-time.Duration(b.quietDaysAtTheEnd) * 24 * time.Hour)
	for range b.recentCartSessions {
		at := fake.Between(recentFrom, now.Add(-time.Hour))
		events = append(events, session(fake, customerID, p, at, 100, 0)...)
	}

	return events
}

// session is one visit: a start, a few product views, maybe a search or wishlist add, and
// with the given chances a cart add and a purchase. Events are spaced minutes apart.
func session(fake *factory.Faker, customerID int64, p profile, at time.Time, cartPercent, buyPercent int) []models.CustomerEvent {
	b := behaviours[p.persona]
	category := p.favoriteCategory
	if fake.Boolean(40) {
		category = fake.Pick(segment.Categories...)
	}

	events := []models.CustomerEvent{
		event(customerID, models.SessionStart, at, map[string]any{"device": fake.Pick("ios", "android", "web")}),
	}
	next := func() time.Time {
		at = at.Add(time.Duration(fake.Number(20, 400)) * time.Second)
		return at
	}

	if fake.Boolean(30) {
		events = append(events, event(customerID, models.Search, next(), map[string]any{
			"query": fake.Pick(searchTerms[category]...), "category": category,
		}))
	}

	productID := 0
	for range fake.Number(1, 3) {
		productID = fake.Number(1000, 9999)
		events = append(events, event(customerID, models.ProductView, next(), map[string]any{
			"category": category, "product_id": productID,
		}))
	}

	if fake.Boolean(10) {
		events = append(events, event(customerID, models.WishlistAdd, next(), map[string]any{
			"category": category, "product_id": productID,
		}))
	}

	if !fake.Boolean(cartPercent) {
		return events
	}
	amount := money(fake.Float(float64(b.minAmount), float64(b.maxAmount)))
	events = append(events, event(customerID, models.AddToCart, next(), map[string]any{
		"category": category, "product_id": productID, "price": amount,
	}))

	if !fake.Boolean(buyPercent) {
		return events
	}

	return append(events, event(customerID, models.Purchase, next(), map[string]any{
		"order_id": "ORD-" + fake.Alphanumeric(10), "amount": amount, "currency": "TRY",
		"category": category, "items": fake.Number(1, 4),
	}))
}

func event(customerID int64, t models.EventType, at time.Time, properties map[string]any) models.CustomerEvent {
	return models.CustomerEvent{
		CustomerID: customerID,
		EventType:  t,
		Properties: db.NewJSON(properties),
		OccurredAt: at,
	}
}

func money(amount float64) float64 {
	return math.Round(amount*100) / 100
}

// consentsFor gives roughly 70% SMS and 60% e-mail opt-ins. Customers without a consent
// row for a channel are treated as not opted in.
func consentsFor(fake *factory.Faker, customerID int64, p profile, now time.Time) []models.CustomerConsent {
	var consents []models.CustomerConsent

	if status, ok := consentStatus(fake, 70, 15); ok {
		source := pickSource(fake, 80, 15)
		consents = append(consents, consent(fake, customerID, models.SMS, status, source, p, now))
	}
	if status, ok := consentStatus(fake, 60, 20); ok {
		source := pickSource(fake, 50, 35)
		consents = append(consents, consent(fake, customerID, models.Email, status, source, p, now))
	}

	return consents
}

func consentStatus(fake *factory.Faker, optInPercent, optOutPercent int) (models.ConsentStatus, bool) {
	n := fake.Number(1, 100)
	switch {
	case n <= optInPercent:
		return models.OptIn, true
	case n <= optInPercent+optOutPercent:
		return models.OptOut, true
	default:
		return "", false
	}
}

func pickSource(fake *factory.Faker, iysPercent, formPercent int) models.ConsentSource {
	n := fake.Number(1, 100)
	switch {
	case n <= iysPercent:
		return models.FromIYS
	case n <= iysPercent+formPercent:
		return models.FromForm
	default:
		return models.FromImport
	}
}

func consent(fake *factory.Faker, customerID int64, channel models.Channel, status models.ConsentStatus, source models.ConsentSource, p profile, now time.Time) models.CustomerConsent {
	at := fake.Between(p.signedUpAt, now)
	c := models.CustomerConsent{
		CustomerID: customerID,
		Channel:    channel,
		Status:     status,
		Source:     source,
		CreatedAt:  at,
		UpdatedAt:  at,
	}
	if source == models.FromIYS {
		c.IYSRef = new("IYS-" + fake.Alphanumeric(12))
	}

	return c
}
