package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// MockModel is the model name the mock reports, so its calls stand apart from real
// ones in ai_generations, the AI panel and the Grafana dashboards. It costs nothing.
const MockModel Model = "mock"

// Mock answers every prompt the application sends with a deterministic, rule-abiding
// reply built from the request itself: the city, channels, discount and A/B wish in a
// brief; the cities in the segment catalog; the approved plan for content. It lets the
// whole flow run without an API key (docker compose up, demos, reviews). It is not a
// test double: tests script llm.Fake instead, so they assert exact outputs.
//
// The replies go through the same Generate path as Claude's: schema decode, business
// rules, correction loop and the ai_generations record.
type Mock struct {
	// Delay imitates the model's latency, so the UI's progress states are visible.
	Delay time.Duration
}

func NewMock() *Mock {
	return &Mock{Delay: 700 * time.Millisecond}
}

func (m *Mock) Complete(ctx context.Context, req Request) (Response, error) {
	if m.Delay > 0 {
		select {
		case <-time.After(m.Delay):
		case <-ctx.Done():
			return Response{}, ctx.Err()
		}
	}

	name, _, _ := strings.Cut(req.Prompt, "@")
	var output any
	switch name {
	case "plan":
		output = mockPlan(req)
	case "segment":
		output = mockSegment(req)
	case "content.sms":
		output = mockSMS(req)
	case "content.email":
		output = mockEmail(req)
	case "theme":
		output = mockTheme(req)
	case "summary":
		output = mockSummary(req)
	default:
		return Response{Model: MockModel}, fmt.Errorf("mock claude has no reply for prompt %s", req.Prompt)
	}

	encoded, err := json.Marshal(output)
	if err != nil {
		return Response{}, err
	}
	turn, err := json.Marshal(map[string]any{
		"role":    "assistant",
		"model":   MockModel,
		"content": []map[string]any{{"type": "text", "text": string(encoded)}},
	})
	if err != nil {
		return Response{}, err
	}

	return Response{Model: MockModel, Output: encoded, Turn: turn}, nil
}

// firstMessage is the request's opening user turn; corrections follow it.
func firstMessage(req Request) string {
	for _, m := range req.Messages {
		if m.Role == User {
			return m.Text
		}
	}

	return ""
}

// corrections counts the correction turns, so a retry can shorten its reply.
func corrections(req Request) int {
	n := 0
	for _, m := range req.Messages {
		if m.Role == User && strings.HasPrefix(m.Text, "Your previous output broke these rules") {
			n++
		}
	}

	return n
}

func between(text, start, end string) string {
	_, after, ok := strings.Cut(text, start)
	if !ok {
		return ""
	}
	if end != "" {
		after, _, _ = strings.Cut(after, end)
	}

	return strings.TrimSpace(after)
}

// fold lowercases Turkish text so "İSTANBUL", "İstanbul" and "istanbul" compare equal.
func fold(s string) string {
	s = strings.NewReplacer("İ", "i", "I", "ı").Replace(s)

	return strings.ToLower(s)
}

func containsAny(text string, words ...string) bool {
	for _, w := range words {
		if strings.Contains(text, w) {
			return true
		}
	}

	return false
}

var mockCities = []string{
	"İstanbul", "Ankara", "İzmir", "Bursa", "Antalya", "Kocaeli", "Adana", "Konya",
	"Gaziantep", "Mersin", "Kayseri", "Eskişehir", "Samsun", "Trabzon",
}

func citiesIn(text string, known []string) []string {
	folded := fold(text)
	var found []string
	for _, city := range known {
		if strings.Contains(folded, fold(city)) {
			found = append(found, city)
		}
	}

	return found
}

var discountPattern = regexp.MustCompile(`%\s?(\d{1,2})|(\d{1,2})\s?%`)

func discountIn(text string) string {
	match := discountPattern.FindStringSubmatch(text)
	if match == nil {
		return ""
	}
	if match[1] != "" {
		return "%" + match[1]
	}

	return "%" + match[2]
}

// shorten cuts text to at most limit characters at a word boundary.
func shorten(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)[:limit]
	if i := strings.LastIndex(string(runes), " "); i > limit/2 {
		return strings.TrimRight(string(runes)[:i], " ,.;:-")
	}

	return string(runes)
}

func plainText(s string) string {
	return strings.NewReplacer("<", "", ">", "").Replace(s)
}

// mockPlan reads the brief. A brief of a few words gets clarification questions, as
// Claude asks when the audience or the offer is missing.
func mockPlan(req Request) map[string]any {
	message := firstMessage(req)
	brief := between(message, "Campaign request:\n", "\nAnswers to your earlier questions:")
	brief, _, _ = strings.Cut(brief, "\n\nYour previous version:")
	brief, _, _ = strings.Cut(brief, "\n\nThe marketer's feedback")
	answers := between(message, "Answers to your earlier questions:\n", "\n\n")
	feedback := between(message, "The marketer's feedback, which this version must address:\n", "")
	text := brief + "\n" + answers
	folded := fold(text)

	if len(strings.Fields(brief)) < 6 && answers == "" {
		return map[string]any{
			"status": "needs_clarification",
			"plan":   nil,
			"questions": []map[string]string{
				{"id": "audience", "question": "Kampanya hangi müşterilere gitsin? (şehir, yaş, alışveriş geçmişi…)", "reason": "Brief'te hedef kitle yok."},
				{"id": "offer", "question": "Bir indirim ya da teklif var mı? Varsa oranı ve geçerlilik süresi nedir?", "reason": "Mesajın ana teklifi belirsiz."},
			},
		}
	}

	var channels []string
	if containsAny(folded, "sms") {
		channels = append(channels, "sms")
	}
	if containsAny(folded, "e-posta", "eposta", "email", "e-mail", "mail") {
		channels = append(channels, "email")
	}
	if len(channels) == 0 {
		channels = []string{"sms", "email"}
	}
	hasEmail := strings.Contains(strings.Join(channels, ","), "email")
	abTest := hasEmail && containsAny(folded, "a/b", "ab test", "a-b")

	cities := citiesIn(text, mockCities)
	place := "Tüm Türkiye"
	if len(cities) > 0 {
		place = strings.Join(cities, ", ")
	}
	discount := discountIn(text)

	name := place + " kampanyası"
	keyMessage := place + " müşterilerine özel fırsat."
	var offer any
	if discount != "" {
		name = place + " " + discount + " indirim"
		keyMessage = place + " müşterilerine özel " + discount + " indirim, kısa süre için geçerli."
		offer = discount + " indirim"
	}
	var timing any
	if containsAny(folded, "hafta sonu", "haftasonu") {
		timing = "Cuma öğleden sonra gönderilsin; hafta sonu boyunca geçerli."
	}

	constraints := []string{}
	if strings.TrimSpace(feedback) != "" {
		constraints = append(constraints, "Pazarlamacının geri bildirimi: "+shorten(feedback, 200))
	}

	return map[string]any{
		"status":    "ready",
		"questions": []any{},
		"plan": map[string]any{
			"name":                 shorten(name, 80),
			"objective":            "Satışları artırmak ve " + place + " müşterilerini yeniden alışverişe davet etmek.",
			"channels":             channels,
			"audience_description": shorten(brief+" "+answers, 600),
			"key_message":          keyMessage,
			"tone":                 "Samimi, net ve kısa",
			"offer":                offer,
			"timing_hint":          timing,
			"ab_test":              abTest,
			"language":             "tr",
			"constraints":          constraints,
		},
	}
}

type mockCatalog struct {
	Fields []struct {
		Field      string   `json:"field"`
		EnumValues []string `json:"enum_values"`
	} `json:"fields"`
}

func catalogCities(system string) []string {
	start := strings.LastIndex(system, "{\n  \"fields\"")
	if start < 0 {
		return mockCities
	}
	var catalog mockCatalog
	if json.NewDecoder(strings.NewReader(system[start:])).Decode(&catalog) != nil {
		return mockCities
	}
	for _, f := range catalog.Fields {
		if f.Field == "city" && len(f.EnumValues) > 0 {
			return f.EnumValues
		}
	}

	return mockCities
}

var agePattern = regexp.MustCompile(`(\d{2})\s*[-–]\s*(\d{2})\s*yaş`)

// mockSegment maps the keywords of an audience description onto the catalog.
func mockSegment(req Request) map[string]any {
	message := firstMessage(req)
	var channels []string
	for _, ch := range strings.Split(between(message, "Channels:", "\n"), ",") {
		if ch = strings.TrimSpace(ch); ch != "" {
			channels = append(channels, ch)
		}
	}
	audience := between(message, "Audience:\n", "\n\nYour previous version:")
	audience, _, _ = strings.Cut(audience, "\n\nThe marketer's feedback")
	folded := fold(audience)

	conditions := []map[string]any{}
	add := func(field, operator string, value any) {
		conditions = append(conditions, map[string]any{"field": field, "operator": operator, "value": value})
	}

	if cities := citiesIn(audience, catalogCities(req.System)); len(cities) > 0 {
		add("city", "in", cities)
	}
	switch {
	case containsAny(folded, "kadın"):
		add("gender", "eq", "female")
	case containsAny(folded, "erkek"):
		add("gender", "eq", "male")
	}
	if match := agePattern.FindStringSubmatch(folded); match != nil {
		var low, high int
		fmt.Sscan(match[1], &low)
		fmt.Sscan(match[2], &high)
		add("age", "between", []int{low, high})
	}
	switch {
	case containsAny(folded, "hiç sipariş vermemiş", "hiç alışveriş yapmamış"):
		add("has_ordered", "is", false)
	case containsAny(folded, "sadık", "sık alışveriş"):
		add("total_orders", "gte", 5)
	case containsAny(folded, "uzun süredir", "kayıp", "pasif", "geri kazan"):
		add("days_since_last_order", "gte", 90)
	}
	if containsAny(folded, "yeni üye", "yeni müşteri", "yeni kayıt") {
		add("signup_days_ago", "lte", 30)
	}

	events := []map[string]any{}
	if containsAny(folded, "sepet") {
		events = append(events, map[string]any{
			"event_type": "add_to_cart", "did": true, "within_days": 14, "min_count": 1, "filters": []any{},
		})
	}
	if len(conditions) == 0 && len(events) == 0 {
		add("has_ordered", "is", true)
		add("last_seen_days_ago", "lte", 90)
	}

	return map[string]any{
		"version":    1,
		"channels":   channels,
		"match":      "all",
		"conditions": conditions,
		"events":     events,
		"exclude":    map[string]any{"no_consent": true, "freq_cap_days": 3},
	}
}

type mockPlanInput struct {
	Name       string  `json:"name"`
	Objective  string  `json:"objective"`
	KeyMessage string  `json:"key_message"`
	Offer      *string `json:"offer"`
	TimingHint *string `json:"timing_hint"`
}

func approvedPlan(message string) mockPlanInput {
	var plan mockPlanInput
	if _, after, ok := strings.Cut(message, "Approved campaign plan:\n"); ok {
		_ = json.NewDecoder(strings.NewReader(after)).Decode(&plan)
	}

	return plan
}

func mockSMS(req Request) map[string]string {
	plan := approvedPlan(firstMessage(req))
	pitch := plan.KeyMessage
	if plan.Offer != nil && *plan.Offer != "" {
		pitch = *plan.Offer + " seni bekliyor"
	}
	// Each correction (too long for two parts) asks for a shorter message.
	limit := []int{70, 50, 30}[min(corrections(req), 2)]

	return map[string]string{"body_text": "{{ad}}, " + shorten(plainText(pitch), limit) + "!"}
}

func mockEmail(req Request) map[string]any {
	message := firstMessage(req)
	plan := approvedPlan(message)
	site := strings.TrimRight(between(message, "Brand site for the call-to-action URL: ", "\n"), "/")
	offer := "Sana özel fırsat"
	if plan.Offer != nil && *plan.Offer != "" {
		offer = *plan.Offer
	}

	subject := offer + " fırsatı seni bekliyor"
	preheader := plan.KeyMessage
	headline := "{{ad}}, " + plainText(plan.Name)
	if strings.Contains(message, "Variant B:") {
		subject = "Son şans: " + offer + " bitmeden yetiş"
		preheader = "Süre dolmadan fırsatı kaçırma."
		headline = "Acele et {{ad}}, " + offer + " sınırlı süre geçerli"
	}
	if corrections(req) > 0 {
		subject = "Hatırlatma: " + subject
	}
	paragraphs := []string{shorten(plainText(plan.KeyMessage), 600), shorten(plainText(plan.Objective), 600)}
	if plan.TimingHint != nil && *plan.TimingHint != "" {
		paragraphs = append(paragraphs, shorten(plainText(*plan.TimingHint), 600))
	}

	return map[string]any{
		"subject":    shorten(plainText(subject), 78),
		"preheader":  shorten(plainText(preheader), 110),
		"headline":   shorten(headline, 90),
		"paragraphs": paragraphs,
		"cta":        map[string]string{"label": "Fırsatı yakala", "url": site + "/kampanya"},
	}
}

var mockColors = []struct{ word, hex string }{
	{"kırmızı", "#dc2626"}, {"mavi", "#2563eb"}, {"yeşil", "#16a34a"}, {"turuncu", "#ea580c"},
	{"mor", "#7c3aed"}, {"siyah", "#111827"}, {"pembe", "#db2777"},
}

// mockTheme keeps the HTML and adds one CSS rule: the colour the request names, or
// rounder buttons.
func mockTheme(req Request) map[string]string {
	message := firstMessage(req)
	html := between(message, "Current theme HTML:\n```html\n", "\n```")
	css := between(message, "Current CSS:\n```css\n", "\n```")
	request := fold(between(message, "Change request:\n", ""))

	rule, summary := "a.cta, .cta a, .button { border-radius: 999px; }", "Butonlar yuvarlatıldı (mock Claude)."
	for _, c := range mockColors {
		if strings.Contains(request, c.word) {
			rule = fmt.Sprintf("a.cta, .cta a, .button { background: %s; border-color: %s; }", c.hex, c.hex)
			summary = "Buton rengi " + c.word + " yapıldı (mock Claude)."
			break
		}
	}

	return map[string]string{"html": html, "css": css + "\n" + rule + "\n", "summary": summary}
}

type mockFunnel struct {
	Sent      int64   `json:"sent"`
	Delivered int64   `json:"delivered"`
	Clicked   int64   `json:"clicked"`
	Converted int64   `json:"converted"`
	Revenue   float64 `json:"revenue"`
	Rates     struct {
		Delivery   float64 `json:"delivery"`
		Click      float64 `json:"click"`
		Conversion float64 `json:"conversion"`
	} `json:"rates"`
}

func mockSummary(req Request) map[string]any {
	var figures struct {
		Name    string `json:"campaign_name"`
		Results struct {
			Total mockFunnel `json:"total"`
		} `json:"results"`
	}
	_ = json.Unmarshal([]byte(between(firstMessage(req), "Campaign results:\n", "")), &figures)
	t := figures.Results.Total
	pct := func(rate float64) string { return fmt.Sprintf("%%%.1f", rate*100) }

	return map[string]any{
		"summary": fmt.Sprintf("Bu özet mock Claude ile yazıldı. %q kampanyasında %d mesaj gönderildi, %d iletildi (%s). "+
			"Tıklama oranı %s, dönüşüm oranı %s; toplam gelir %.2f TL.",
			figures.Name, t.Sent, t.Delivered, pct(t.Rates.Delivery), pct(t.Rates.Click), pct(t.Rates.Conversion), t.Revenue),
		"highlights": []string{
			fmt.Sprintf("Teslim oranı %s.", pct(t.Rates.Delivery)),
			fmt.Sprintf("%d tıklama ve %d dönüşüm.", t.Clicked, t.Converted),
		},
		"recommendations": []map[string]string{
			{"title": "Konu satırını test edin", "detail": "Bir sonraki kampanyada yalnız konu satırını değiştiren bir A/B testi kurun.", "area": "İçerik"},
			{"title": "Gönderim saatini deneyin", "detail": "Aynı kitleye farklı bir saatte gönderip tıklama oranını karşılaştırın.", "area": "Zamanlama"},
		},
	}
}
