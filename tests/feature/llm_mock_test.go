package feature_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/brand"
	"app/content"
	"app/insights"
	"app/llm"
	"app/models"
	"app/planning"
	"app/segment"
	"app/sms"
	"app/tests"
	"app/theme"
)

// The mock Claude must give answers that pass the same schema and business rules as
// Claude's, or `docker compose up` without an API key would stop at the first step.

func mockService() *llm.Service {
	return service(&llm.Mock{})
}

func TestTheMockPlansABriefThatNamesItsAudienceAndOffer(t *testing.T) {
	client := tests.New(t)

	result, err := planning.Generate(client.Context(), mockService(), planning.Input{
		Brief: "İstanbul'daki müşterilere bu hafta sonuna özel %20 indirim; SMS ve e-posta, e-postada A/B testi.",
		Today: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != planning.Ready || result.Plan == nil {
		t.Fatalf("status %s, want a ready plan", result.Status)
	}
	p := result.Plan
	if len(p.Channels) != 2 || !p.ABTest || p.Offer == nil || *p.Offer != "%20 indirim" || p.TimingHint == nil {
		t.Errorf("plan %+v", p)
	}
	client.AssertDatabaseHas("ai_generations", db.Values{"prompt_version": "plan@v1", "model": "mock", "status": "succeeded"})
}

func TestTheMockAsksAboutAVagueBrief(t *testing.T) {
	client := tests.New(t)

	result, err := planning.Generate(client.Context(), mockService(), planning.Input{Brief: "Kampanya yapalım", Today: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != planning.NeedsClarification || len(result.Questions) == 0 {
		t.Errorf("result %+v, want clarification questions", result)
	}
}

func TestTheMockWritesAValidSegmentFromTheCatalog(t *testing.T) {
	client := tests.New(t)

	def, err := segment.Generate(client.Context(), mockService(), segment.NewCatalog([]string{"Ankara", "İstanbul"}), segment.GenerateInput{
		AudienceDescription: "İstanbul'da yaşayan, son iki haftada sepete ürün ekleyen kadın müşteriler",
		Channels:            []models.Channel{models.SMS, models.Email},
	})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(def)
	for _, want := range []string{`"field":"city"`, `"İstanbul"`, `"field":"gender"`, `"add_to_cart"`, `"no_consent":true`} {
		if !strings.Contains(string(encoded), want) {
			t.Errorf("definition %s has no %s", encoded, want)
		}
	}
}

func TestTheMockWritesContentWithinTheChannelRules(t *testing.T) {
	client := tests.New(t)
	in := contentInput(true)
	offer := "%20 indirim"
	in.Plan.Offer = &offer

	message, err := content.GenerateSMS(client.Context(), mockService(), content.SMSInput{
		Input: in, Audience: sms.AudienceOf([]string{"Abdurrahman", "Şükrü"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if message.Info.Parts > content.MaxSMSParts || !strings.Contains(message.Body, sms.Placeholder) {
		t.Errorf("sms %+v", message)
	}

	a, err := content.GenerateEmail(client.Context(), mockService(), content.EmailInput{Input: in, Variant: models.VariantA})
	if err != nil {
		t.Fatal(err)
	}
	b, err := content.GenerateEmail(client.Context(), mockService(), content.EmailInput{
		Input: in, Variant: models.VariantB, AvoidSubject: a.Subject,
	})
	if err != nil {
		t.Fatal(err)
	}
	if a.Subject == b.Subject || !brand.Defaults.AllowsLink(b.CTA.URL) {
		t.Errorf("variants A %q and B %q, B link %q", a.Subject, b.Subject, b.CTA.URL)
	}
}

func TestTheMockEditsAThemeAndSummarisesResults(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	current, err := model.Query[models.BrandTheme]().First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	edit, err := theme.Chat(ctx, mockService(), &current, "Butonları kırmızı yap")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(edit.CSS, "#dc2626") {
		t.Errorf("theme css has no red: %s", edit.Summary)
	}

	response, err := (&llm.Mock{}).Complete(ctx, llm.Request{
		Prompt:   "summary@v1",
		Messages: []llm.Message{llm.UserMessage(`Campaign results:` + "\n" + `{"campaign_name":"Test","results":{"total":{"sent":100,"delivered":95,"clicked":7,"converted":2,"revenue":1500,"rates":{"delivery":0.95,"click":0.07,"conversion":0.02}}}}`)},
	})
	if err != nil {
		t.Fatal(err)
	}
	var summary insights.Output
	if err := json.Unmarshal(response.Output, &summary); err != nil {
		t.Fatal(err)
	}
	if problems := insights.Validate(summary); len(problems) > 0 {
		t.Errorf("summary breaks the rules: %v", problems)
	}
}

func TestWithoutAnAPIKeyTheAppUsesTheMockAndSaysSo(t *testing.T) {
	client := tests.SignedIn(t, laraveltest.Env(map[string]string{"LLM_DRIVER": "anthropic", "ANTHROPIC_API_KEY": ""}))

	client.Get("/campaigns").AssertOK().AssertProp("llmMocked", true)
}
