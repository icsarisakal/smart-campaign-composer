// Package theme renders e-mails into the brand theme, an html/template document that
// the marketer edits by hand or by chatting with Claude, and keeps every change as a
// revision.
package theme

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/brand"
	"app/models"
)

//go:embed default.html
var DefaultHTML string

//go:embed default.css
var DefaultCSS string

const (
	maxHTML = 50_000
	maxCSS  = 20_000
)

// Data is what a theme receives. The text fields are plain text: html/template escapes
// them, so content never injects markup.
type Data struct {
	BrandName      string
	SiteURL        string
	Preheader      string
	Headline       string
	Paragraphs     []string
	CTALabel       string
	CTAURL         string
	UnsubscribeURL string
	Year           int
	CSS            template.CSS
}

// Render fills the theme with data.
func Render(html, css string, data Data) (string, error) {
	tmpl, err := template.New("theme").Option("missingkey=error").Parse(html)
	if err != nil {
		return "", err
	}

	data.CSS = template.CSS(css)
	var out bytes.Buffer
	if err := tmpl.Execute(&out, data); err != nil {
		return "", err
	}

	return out.String(), nil
}

// SampleData is the content the editor previews a theme with.
func SampleData(b brand.Settings, now time.Time) Data {
	return Data{
		BrandName: b.Name,
		SiteURL:   b.SiteURL,
		Preheader: "Sepetindeki ürünler için %15 indirim seni bekliyor.",
		Headline:  "Ayşe, sepetini unutma!",
		Paragraphs: []string{
			"Geçen hafta sepetine eklediğin ürünler hâlâ seni bekliyor. Bu hafta sonuna kadar SEPET15 koduyla %15 indirimli alabilirsin.",
			"Stoklar sınırlı; favorilerin tükenmeden siparişini tamamla.",
		},
		CTALabel:       "Sepete dön",
		CTAURL:         strings.TrimRight(b.SiteURL, "/") + "/sepet",
		UnsubscribeURL: b.UnsubscribeURL,
		Year:           now.Year(),
	}
}

var (
	forbiddenHTML = []*regexp.Regexp{
		regexp.MustCompile(`(?i)<\s*script`),
		regexp.MustCompile(`(?i)javascript:`),
		regexp.MustCompile(`(?i)\son[a-z]+\s*=`),
		regexp.MustCompile(`(?i)<\s*(iframe|form|object|embed|base|input|button)\b`),
		regexp.MustCompile(`(?i)http-equiv`),
	}
	forbiddenCSS = []*regexp.Regexp{
		regexp.MustCompile(`(?i)</\s*style`),
		regexp.MustCompile(`(?i)expression\s*\(`),
		regexp.MustCompile(`(?i)javascript:`),
		regexp.MustCompile(`(?i)@import`),
		regexp.MustCompile(`(?i)behavior\s*:`),
	}
)

// required are the slots every theme must show; a theme that hides the unsubscribe
// link or the call to action cannot be used for campaigns.
var required = []struct {
	name   string
	marker func(*Data) *string
}{
	{"{{.Preheader}}", func(d *Data) *string { return &d.Preheader }},
	{"{{.Headline}}", func(d *Data) *string { return &d.Headline }},
	{"{{.CTALabel}}", func(d *Data) *string { return &d.CTALabel }},
	{"{{.CTAURL}}", func(d *Data) *string { return &d.CTAURL }},
	{"{{.UnsubscribeURL}}", func(d *Data) *string { return &d.UnsubscribeURL }},
}

// Validate checks that html and css are safe, parse, render, and show every required
// slot and the paragraphs. The problems are written for whoever has to fix them.
func Validate(html, css string) []string {
	var problems []string
	if strings.TrimSpace(html) == "" {
		return []string{"html must not be empty"}
	}
	if len(html) > maxHTML {
		problems = append(problems, fmt.Sprintf("html must be at most %d bytes", maxHTML))
	}
	if len(css) > maxCSS {
		problems = append(problems, fmt.Sprintf("css must be at most %d bytes", maxCSS))
	}
	for _, re := range forbiddenHTML {
		if match := re.FindString(html); match != "" {
			problems = append(problems, fmt.Sprintf("html must not contain %q: no scripts, event handlers, forms, frames or redirects", strings.TrimSpace(match)))
		}
	}
	for _, re := range forbiddenCSS {
		if match := re.FindString(css); match != "" {
			problems = append(problems, fmt.Sprintf("css must not contain %q", strings.TrimSpace(match)))
		}
	}
	if len(problems) > 0 {
		return problems
	}

	data := Data{BrandName: "marker-brand", SiteURL: "https://marker.example/site", Paragraphs: []string{"marker-paragraph"}, Year: 2026}
	for i, slot := range required {
		*slot.marker(&data) = fmt.Sprintf("marker-slot-%d", i)
	}
	data.CTAURL = "https://marker.example/cta"
	data.UnsubscribeURL = "https://marker.example/unsubscribe"

	out, err := Render(html, css, data)
	if err != nil {
		return []string{"the template does not render: " + err.Error()}
	}
	for _, slot := range required {
		if !strings.Contains(out, *slot.marker(&data)) {
			problems = append(problems, "the template must show "+slot.name)
		}
	}
	if !strings.Contains(out, "marker-paragraph") {
		problems = append(problems, "the template must show every paragraph with {{range .Paragraphs}}{{.}}{{end}}")
	}

	return problems
}

// InvalidError lists why a theme cannot be saved.
type InvalidError struct {
	Problems []string
}

func (e *InvalidError) Error() string {
	return "invalid theme: " + strings.Join(e.Problems, "; ")
}

// Save validates html and css, writes them to the theme and records a revision.
func Save(ctx context.Context, t *models.BrandTheme, html, css string, source models.RevisionSource, prompt *string) error {
	if problems := Validate(html, css); len(problems) > 0 {
		return &InvalidError{Problems: problems}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, t, db.Values{"html": html, "css": css}); err != nil {
			return err
		}
		revision := models.ThemeRevision{BrandThemeID: t.ID, HTML: html, CSS: css, Source: source, ChatPrompt: prompt}
		if err := model.Create(ctx, &revision); err != nil {
			return err
		}

		// A chat edit is Claude's work; the revision keeps the HTML and CSS.
		actor := models.ByUser
		if source == models.FromChat {
			actor = models.ByAI
		}
		diff := map[string]any{"revision_id": revision.ID, "source": source}
		if prompt != nil {
			diff["prompt"] = *prompt
		}

		return audit.Record(ctx, audit.Entry{EntityType: audit.BrandTheme, EntityID: t.ID, Action: "edited", Actor: actor, Diff: diff})
	})
}

// Restore makes an earlier revision current again, as a new revision.
func Restore(ctx context.Context, t *models.BrandTheme, revisionID int64) error {
	revision, err := model.Query[models.ThemeRevision]().
		WhereEq("brand_theme_id", t.ID).
		WhereEq("id", revisionID).
		First(ctx)
	if err != nil {
		return err
	}

	note := fmt.Sprintf("Sürüm #%d geri yüklendi", revision.ID)

	return Save(ctx, t, revision.HTML, revision.CSS, models.FromManual, &note)
}

// Preview renders t with the sample content.
func Preview(ctx context.Context, html, css string) (string, error) {
	b, err := brand.Load(ctx)
	if err != nil {
		return "", err
	}

	return Render(html, css, SampleData(b, date.Now(ctx)))
}
