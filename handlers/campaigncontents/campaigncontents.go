// Package campaigncontents saves the marketer's edit of an SMS or e-mail variant.
package campaigncontents

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/campaigns"
	"app/content"
	"app/models"
)

type UpdateContent struct {
	BodyText   *string  `json:"body_text"`
	Subject    string   `json:"subject"`
	Preheader  string   `json:"preheader"`
	Headline   string   `json:"headline"`
	Paragraphs []string `json:"paragraphs"`
	CTALabel   string   `json:"cta_label"`
	CTAURL     string   `json:"cta_url"`
}

func Update(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	stored, err := model.FromRoute[models.CampaignContent](r, "content")
	if err != nil {
		return web.Fail(err)
	}
	if stored.CampaignID != c.ID {
		return web.Abort(http.StatusNotFound)
	}
	// The channel rules check every field, so the request only needs to decode...
	var form UpdateContent
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}

	var problems []string
	if stored.Channel == models.SMS {
		body := ""
		if form.BodyText != nil {
			body = *form.BodyText
		}
		problems, err = campaigns.UpdateSMS(r, c.ID, body)
	} else {
		problems, err = campaigns.UpdateEmail(r, c.ID, stored.Variant, content.EmailBlocks{
			Subject: form.Subject, Preheader: form.Preheader, Headline: form.Headline, Paragraphs: nonEmpty(form.Paragraphs),
			CTA: content.CTA{Label: form.CTALabel, URL: form.CTAURL},
		})
	}
	if message, ok := campaigns.Explain(err); ok {
		inertia.Flash(r, "error", message)
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if len(problems) > 0 {
		return web.Invalid("content", strings.Join(problems, "\n"))
	}

	inertia.Flash(r, "toast", "İçerik kaydedildi.")

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}

func nonEmpty(paragraphs []string) []string {
	var kept []string
	for _, p := range paragraphs {
		if strings.TrimSpace(p) != "" {
			kept = append(kept, strings.TrimSpace(p))
		}
	}

	return kept
}
