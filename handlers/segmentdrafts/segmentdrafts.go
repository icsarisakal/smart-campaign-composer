// Package segmentdrafts asks Claude to write a segment definition for the lab page.
package segmentdrafts

import (
	"encoding/json"
	"errors"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/llm"
	"app/models"
	"app/segment"
	"app/services"
)

type StoreDraft struct {
	Description string   `json:"description"`
	Channels    []string `json:"channels"`
}

func (f *StoreDraft) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Description, rule.Required, rule.Max(2000)),
		rule.Field(&f.Channels, rule.Required, rule.Each(rule.In(string(models.SMS), string(models.Email)), rule.Distinct)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreDraft]()
	if err != nil {
		return web.Fail(err)
	}

	catalog, err := segment.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	channels := make([]models.Channel, 0, len(form.Channels))
	for _, ch := range form.Channels {
		channels = append(channels, models.Channel(ch))
	}

	def, err := segment.Generate(r, services.From(r).LLM, catalog, segment.GenerateInput{
		AudienceDescription: form.Description,
		Channels:            channels,
	})
	if message, ok := explain(err); ok {
		return web.Invalid("description", message)
	}
	if err != nil {
		return web.Fail(err)
	}

	encoded, err := json.MarshalIndent(def, "", "  ")
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "definition", string(encoded))

	return web.Back()
}

// explain turns the errors a marketer can act on into a message for the form.
func explain(err error) (string, bool) {
	var invalid *llm.InvalidOutputError
	var refusal *llm.RefusalError
	switch {
	case err == nil:
		return "", false
	case errors.As(err, &invalid):
		return "Claude geçerli bir segment üretemedi: " + strings.Join(invalid.Problems, "; "), true
	case errors.As(err, &refusal):
		return "Claude bu isteği yanıtlamadı. Tarifi değiştirip tekrar deneyin.", true
	}
	if _, retryable := llm.RetryAfter(err); retryable {
		return "Claude şu an yanıt veremiyor. Biraz sonra tekrar deneyin.", true
	}

	return "", false
}
