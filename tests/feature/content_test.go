package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/brand"
	"app/content"
	"app/database/factories"
	"app/llm"
	"app/models"
	"app/planning"
	"app/sms"
	"app/tests"
)

func contentInput(abTest bool) content.Input {
	return content.Input{
		Plan: planning.Plan{
			Name: "Kış bakım", Objective: "Satış", Channels: []models.Channel{models.SMS, models.Email},
			AudienceDescription: "Kozmetik alıcıları", KeyMessage: "Kış setlerinde %20 indirim", Tone: "samimi",
			ABTest: abTest, Language: "tr", Constraints: []string{},
		},
		Brand: brand.Defaults,
	}
}

func TestGenerateSMSCorrectsAMessageThatIsTooLong(t *testing.T) {
	client := tests.SignedIn(t)
	long := "Kış " + strings.Repeat("indirimi ", 20)
	short := "Kışa %20 indirim, kod KIS20."
	fake := llm.NewFake().Reply(map[string]string{"body_text": long}).Reply(map[string]string{"body_text": short})

	message, err := content.GenerateSMS(client.Context(), service(fake), content.SMSInput{
		Input: contentInput(false), Audience: sms.AudienceOf([]string{"Ali"}),
	})
	if err != nil {
		t.Fatal(err)
	}

	if message.Body != short || message.Info.Parts != 1 || message.Info.Encoding != models.UCS2 {
		t.Errorf("message = %+v", message)
	}
	if !strings.HasSuffix(message.Message, brand.Defaults.SMSOptOut) {
		t.Errorf("message %q does not end with the opt-out text", message.Message)
	}
	correction := fake.Requests[1].Messages[2].Text
	if !strings.Contains(correction, "it must fit in 2 parts") || !strings.Contains(correction, "UCS-2 because of ı ş") {
		t.Errorf("correction = %q, want the size and the letters that caused UCS-2", correction)
	}
	if !strings.Contains(fake.Requests[0].Messages[0].Text, brand.Defaults.SMSOptOut) {
		t.Error("the request should tell Claude the opt-out text")
	}
	client.AssertDatabaseHas("ai_generations", db.Values{"prompt_version": "content.sms@v1", "attempt": 2, "status": "succeeded"})
}

func emailBlocks(subject string) content.EmailBlocks {
	return content.EmailBlocks{
		Subject: subject, Preheader: "KIS20 ile 15 Aralık'a kadar", Headline: "{{ad}}, kış bakımı zamanı",
		Paragraphs: []string{"Setlerde %20 indirim.", "Stoklar sınırlı."},
		CTA:        content.CTA{Label: "Setleri keşfet", URL: "https://shop.example.com/kis"},
	}
}

func TestGenerateEmailVariantBMustUseAnotherSubject(t *testing.T) {
	client := tests.SignedIn(t)
	fake := llm.NewFake().Reply(emailBlocks("Kış setlerinde %20 indirim")).Reply(emailBlocks("Son 3 gün: KIS20 bitiyor"))

	blocks, err := content.GenerateEmail(client.Context(), service(fake), content.EmailInput{
		Input: contentInput(true), Variant: models.VariantB, AvoidSubject: "Kış setlerinde %20 indirim",
	})
	if err != nil {
		t.Fatal(err)
	}

	if blocks.Subject != "Son 3 gün: KIS20 bitiyor" {
		t.Errorf("subject = %q", blocks.Subject)
	}
	if !strings.Contains(fake.Requests[0].Messages[0].Text, "Variant B") {
		t.Error("the request should give variant B its angle")
	}
}

func TestRenderAndStoreAnEmail(t *testing.T) {
	client := tests.SignedIn(t)
	ctx := client.Context()
	campaign := client.Create(factories.Campaign)
	theme, err := content.DefaultTheme(ctx)
	if err != nil {
		t.Fatal(err)
	}

	email, err := content.RenderEmail(ctx, theme, brand.Defaults, emailBlocks("Kış indirimi"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(email.HTML, "{{ad}}, kış bakımı zamanı") || !strings.Contains(email.HTML, brand.Defaults.UnsubscribeURL) {
		t.Error("rendered HTML lacks the headline placeholder or the unsubscribe link")
	}
	if !strings.Contains(email.Text, "Setleri keşfet: https://shop.example.com/kis") {
		t.Errorf("plain text = %q", email.Text)
	}

	first, err := content.StoreEmail(ctx, campaign.ID, models.VariantA, email)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &first, db.Values{"approval": models.Approved}); err != nil {
		t.Fatal(err)
	}
	second, err := content.StoreEmail(ctx, campaign.ID, models.VariantA, email)
	if err != nil {
		t.Fatal(err)
	}

	if second.ID != first.ID || second.Version != 2 || second.Approval != models.Pending {
		t.Errorf("stored again = id %d version %d %s; want the same row, version 2, pending", second.ID, second.Version, second.Approval)
	}
}

func TestStoreSMSRecordsItsEncodingAndParts(t *testing.T) {
	client := tests.SignedIn(t)
	campaign := client.Create(factories.Campaign)
	message := content.MeasureSMS("Kış indirimi başladı", brand.Defaults.SMSOptOut, sms.Audience{})

	stored, err := content.StoreSMS(client.Context(), campaign.ID, message)
	if err != nil {
		t.Fatal(err)
	}

	if *stored.SMSEncoding != models.UCS2 || *stored.SMSParts != 1 || *stored.BodyText != "Kış indirimi başladı" {
		t.Errorf("stored = %+v", stored)
	}
}

func TestTheDefaultThemeShipsWithTheSchema(t *testing.T) {
	client := tests.SignedIn(t)

	client.AssertDatabaseHas("brand_themes", db.Values{"name": "Varsayılan", "is_default": true})
	client.AssertDatabaseCount("theme_revisions", 1)
}
