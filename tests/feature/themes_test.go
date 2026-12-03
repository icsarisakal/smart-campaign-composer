package feature_test

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/content"
	"app/llm"
	"app/models"
	"app/services"
	"app/tests"
	"app/theme"
)

func TestTheThemesPageListsTheDefaultTheme(t *testing.T) {
	client := tests.SignedIn(t)

	client.Get("/themes").
		AssertOK().
		AssertInertia("Themes/Index").
		AssertProp("themes.0.name", "Varsayılan").
		AssertProp("themes.0.is_default", true)
}

func TestANewThemeStartsAsACopyOfTheDefault(t *testing.T) {
	client := tests.SignedIn(t)

	client.Post("/themes", url.Values{"name": {"Kış"}}).AssertOK().AssertInertia("Themes/Edit")

	copied, err := model.Query[models.BrandTheme]().WhereEq("name", "Kış").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if copied.IsDefault || copied.HTML != theme.DefaultHTML {
		t.Errorf("copy = default %v, same html %v", copied.IsDefault, copied.HTML == theme.DefaultHTML)
	}
}

func TestTheEditPageRendersThePreview(t *testing.T) {
	client := tests.SignedIn(t)
	def := defaultTheme(t, client.Context())

	page := client.Get(fmt.Sprintf("/themes/%d", def.ID)).AssertOK().AssertInertia("Themes/Edit")

	if preview := page.Prop[string]("preview"); !strings.Contains(preview, "Ayşe, sepetini unutma!") {
		t.Error("preview should render the sample content")
	}
}

func TestSavingAThemeByHandAddsARevision(t *testing.T) {
	client := tests.SignedIn(t)
	def := defaultTheme(t, client.Context())
	css := strings.TrimSpace(strings.Replace(theme.DefaultCSS, "#1f1d1a", "#c2410c", 1))

	client.Put(fmt.Sprintf("/themes/%d", def.ID), url.Values{"name": {"Varsayılan"}, "html": {def.HTML}, "css": {css}}).
		AssertRedirect(fmt.Sprintf("/themes/%d", def.ID))

	client.AssertDatabaseHas("brand_themes", db.Values{"id": def.ID, "css": css})
	client.AssertDatabaseHas("theme_revisions", db.Values{"brand_theme_id": def.ID, "css": css, "source": "manual"})
}

func TestAnUnsafeThemeIsRejected(t *testing.T) {
	client := tests.SignedIn(t)
	def := defaultTheme(t, client.Context())
	html := strings.Replace(def.HTML, "</body>", "<script>alert(1)</script></body>", 1)

	client.Put(fmt.Sprintf("/themes/%d", def.ID), url.Values{"name": {"Varsayılan"}, "html": {html}, "css": {def.CSS}}).
		AssertInvalid("html")
	client.AssertDatabaseCount("theme_revisions", 1)
}

func TestClaudeEditsAThemeAsAChatRevision(t *testing.T) {
	client := tests.SignedIn(t)
	def := defaultTheme(t, client.Context())
	broken := strings.Replace(def.HTML, `<a href="{{.UnsubscribeURL}}">Abonelikten çık</a>`, "", 1)
	orange := strings.Replace(theme.DefaultCSS, "background: #1f1d1a", "background: #ea580c", 1)
	services.From(client.Context()).LLM.Client.(*llm.Fake).
		Reply(theme.Edit{HTML: broken, CSS: orange, Summary: "Butonlar turuncu."}).
		Reply(theme.Edit{HTML: def.HTML, CSS: orange, Summary: "Butonlar turuncu."})

	client.Post(fmt.Sprintf("/themes/%d/chat", def.ID), url.Values{"request": {"butonları turuncu yap"}}).
		AssertRedirect(fmt.Sprintf("/themes/%d", def.ID)).
		AssertFlash("toast", "Butonlar turuncu.")

	client.AssertDatabaseHas("theme_revisions", db.Values{"brand_theme_id": def.ID, "source": "chat", "chat_prompt": "butonları turuncu yap", "css": orange})
	client.AssertDatabaseHas("ai_generations", db.Values{"step": "theme", "attempt": 1, "status": "invalid"})
}

func TestARevisionCanBeRestored(t *testing.T) {
	client := tests.SignedIn(t)
	ctx := client.Context()
	def := defaultTheme(t, ctx)
	original, err := model.Query[models.ThemeRevision]().WhereEq("brand_theme_id", def.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := theme.Save(ctx, &def, def.HTML, "body { color: red; }", models.FromManual, nil); err != nil {
		t.Fatal(err)
	}

	client.Post(fmt.Sprintf("/themes/%d/revisions/%d/restore", def.ID, original.ID), nil).
		AssertRedirect(fmt.Sprintf("/themes/%d", def.ID))

	client.AssertDatabaseHas("brand_themes", db.Values{"id": def.ID, "css": theme.DefaultCSS})
	client.AssertDatabaseCount("theme_revisions", 3)
}

func TestAnotherThemeCanBecomeTheDefault(t *testing.T) {
	client := tests.SignedIn(t)
	client.Post("/themes", url.Values{"name": {"Kış"}})
	winter, err := model.Query[models.BrandTheme]().WhereEq("name", "Kış").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Post(fmt.Sprintf("/themes/%d/default", winter.ID), nil).AssertRedirect("/themes")

	client.AssertDatabaseHas("brand_themes", db.Values{"name": "Kış", "is_default": true})
	client.AssertDatabaseHas("brand_themes", db.Values{"name": "Varsayılan", "is_default": false})
}

func TestTheBrandSettingsRejectAnOptOutOutsideGSM7(t *testing.T) {
	client := tests.SignedIn(t)

	client.Put("/settings/brand", url.Values{
		"name": {"Demo"}, "site_url": {"https://demo.example.com"},
		"sms_opt_out": {"İptal için RET yazın"}, "unsubscribe_url": {"https://demo.example.com/iptal"},
	}).AssertInvalid("sms_opt_out")

	client.Put("/settings/brand", url.Values{
		"name": {"Demo"}, "site_url": {"https://demo.example.com/"},
		"sms_opt_out": {"Iptal icin RET yazin"}, "unsubscribe_url": {"https://demo.example.com/iptal"},
	}).AssertRedirect("/settings/brand")

	client.Get("/settings/brand").AssertOK().
		AssertProp("settings.site_url", "https://demo.example.com").
		AssertProp("optOut.encoding", "gsm7")
}

func defaultTheme(t *testing.T, ctx context.Context) models.BrandTheme {
	t.Helper()
	def, err := content.DefaultTheme(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return def
}
