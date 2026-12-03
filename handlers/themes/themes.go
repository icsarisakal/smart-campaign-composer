// Package themes lists, creates and edits the brand's e-mail themes.
package themes

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/content"
	"app/models"
	"app/services"
	"app/theme"
)

type themeSummary struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	IsDefault bool      `json:"is_default"`
	UpdatedAt time.Time `json:"updated_at"`
}

func Index(r *web.Request) *web.Response {
	themes, err := model.Query[models.BrandTheme]().OrderByDesc("is_default").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	summaries := make([]themeSummary, 0, len(themes))
	for _, t := range themes {
		summaries = append(summaries, themeSummary{t.ID, t.Name, t.IsDefault, t.UpdatedAt})
	}

	return inertia.Render("Themes/Index", inertia.Props{"themes": summaries})
}

type StoreTheme struct {
	Name string `json:"name"`
}

func (f *StoreTheme) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)))
}

// Store creates a theme as a copy of the default one.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTheme]()
	if err != nil {
		return web.Fail(err)
	}

	base, err := content.DefaultTheme(r)
	if err != nil {
		return web.Fail(err)
	}

	t := models.BrandTheme{Name: form.Name, HTML: base.HTML, CSS: base.CSS}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &t); err != nil {
			return err
		}
		note := "\"" + base.Name + "\" temasından kopyalandı"
		if err := model.Create(ctx, &models.ThemeRevision{BrandThemeID: t.ID, HTML: t.HTML, CSS: t.CSS, Source: models.FromManual, ChatPrompt: &note}); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{
			EntityType: audit.BrandTheme, EntityID: t.ID, Action: "created", Actor: models.ByUser,
			Diff: map[string]any{"name": t.Name, "copied_from": base.ID},
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("themes.edit", "theme", t.ID)
}

type revisionSummary struct {
	ID         int64                 `json:"id"`
	Source     models.RevisionSource `json:"source"`
	ChatPrompt *string               `json:"chat_prompt"`
	CreatedAt  time.Time             `json:"created_at"`
}

func Edit(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.BrandTheme](r, "theme")
	if err != nil {
		return web.Fail(err)
	}

	revisions, err := model.Query[models.ThemeRevision]().WhereEq("brand_theme_id", t.ID).OrderByDesc("id").Limit(30).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	history := make([]revisionSummary, 0, len(revisions))
	for _, rev := range revisions {
		history = append(history, revisionSummary{rev.ID, rev.Source, rev.ChatPrompt, rev.CreatedAt})
	}

	preview, err := theme.Preview(r, t.HTML, t.CSS)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := services.From(r).LLM.Settings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Themes/Edit", inertia.Props{
		"theme":     themeSummary{t.ID, t.Name, t.IsDefault, t.UpdatedAt},
		"html":      t.HTML,
		"css":       t.CSS,
		"preview":   preview,
		"revisions": history,
		"model":     settings.Model.Label(),
	})
}

type UpdateTheme struct {
	Name string  `json:"name"`
	HTML string  `json:"html"`
	CSS  *string `json:"css"`
}

func (f *UpdateTheme) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.HTML, rule.Required),
	)
}

// Update saves a hand edit as a new revision.
func Update(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.BrandTheme](r, "theme")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateTheme]()
	if err != nil {
		return web.Fail(err)
	}

	css := ""
	if form.CSS != nil {
		css = *form.CSS
	}
	if err := theme.Save(r, &t, form.HTML, css, models.FromManual, nil); err != nil {
		var invalid *theme.InvalidError
		if errors.As(err, &invalid) {
			return web.Invalid("html", strings.Join(invalid.Problems, "\n"))
		}
		return web.Fail(err)
	}
	if form.Name != t.Name {
		if err := model.Update(r, &t, db.Values{"name": form.Name}); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "toast", "Tema kaydedildi.")

	return web.RedirectRoute("themes.edit", "theme", t.ID)
}
