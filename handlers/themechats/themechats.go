// Package themechats changes a theme by asking Claude in plain language.
package themechats

import (
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/llm"
	"app/models"
	"app/services"
	"app/theme"
)

type StoreChat struct {
	Request string `json:"request"`
}

func (f *StoreChat) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Request, rule.Required, rule.Max(1000)))
}

func Store(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.BrandTheme](r, "theme")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreChat]()
	if err != nil {
		return web.Fail(err)
	}

	edit, err := theme.Chat(r, services.From(r).LLM, &t, form.Request)
	if message, ok := explain(err); ok {
		return web.Invalid("request", message)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", edit.Summary)

	return web.RedirectRoute("themes.edit", "theme", t.ID)
}

func explain(err error) (string, bool) {
	var invalid *llm.InvalidOutputError
	var refusal *llm.RefusalError
	switch {
	case err == nil:
		return "", false
	case errors.As(err, &invalid):
		return "Claude geçerli bir tema üretemedi: " + strings.Join(invalid.Problems, "; "), true
	case errors.As(err, &refusal):
		return "Claude bu isteği yanıtlamadı. İsteği değiştirip tekrar deneyin.", true
	}
	if _, retryable := llm.RetryAfter(err); retryable {
		return "Claude şu an yanıt veremiyor. Biraz sonra tekrar deneyin.", true
	}

	return "", false
}
