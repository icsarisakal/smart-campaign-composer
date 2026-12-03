package content

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/brand"
	"app/models"
	"app/theme"
)

// Email is a rendered e-mail. HTML and Text keep the {{ad}} placeholder; the sender
// fills it per recipient.
type Email struct {
	Blocks EmailBlocks `json:"blocks"`
	HTML   string      `json:"html"`
	Text   string      `json:"text"`
}

// RenderEmail lays blocks out in the theme and writes the plain-text alternative.
func RenderEmail(ctx context.Context, t models.BrandTheme, b brand.Settings, blocks EmailBlocks) (Email, error) {
	html, err := theme.Render(t.HTML, t.CSS, theme.Data{
		BrandName:      b.Name,
		SiteURL:        b.SiteURL,
		Preheader:      blocks.Preheader,
		Headline:       blocks.Headline,
		Paragraphs:     blocks.Paragraphs,
		CTALabel:       blocks.CTA.Label,
		CTAURL:         blocks.CTA.URL,
		UnsubscribeURL: b.UnsubscribeURL,
		Year:           date.Now(ctx).Year(),
	})
	if err != nil {
		return Email{}, err
	}

	return Email{Blocks: blocks, HTML: html, Text: plainText(b, blocks)}, nil
}

func plainText(b brand.Settings, blocks EmailBlocks) string {
	var text strings.Builder
	text.WriteString(blocks.Headline + "\n\n")
	for _, p := range blocks.Paragraphs {
		text.WriteString(p + "\n\n")
	}
	text.WriteString(blocks.CTA.Label + ": " + blocks.CTA.URL + "\n\n")
	text.WriteString("--\n" + b.Name + "\nAbonelikten çık: " + b.UnsubscribeURL + "\n")

	return text.String()
}

// DefaultTheme returns the theme marked as default.
func DefaultTheme(ctx context.Context) (models.BrandTheme, error) {
	return model.Query[models.BrandTheme]().WhereEq("is_default", true).First(ctx)
}

// StoreSMS writes the campaign's SMS content.
func StoreSMS(ctx context.Context, campaignID int64, s SMS) (models.CampaignContent, error) {
	return store(ctx, models.CampaignContent{
		CampaignID:  campaignID,
		Channel:     models.SMS,
		Variant:     models.VariantA,
		BodyText:    new(s.Body),
		SMSEncoding: new(s.Info.Encoding),
		SMSParts:    new(int64(s.Info.Parts)),
	})
}

// StoreEmail writes one e-mail variant of the campaign.
func StoreEmail(ctx context.Context, campaignID int64, variant models.Variant, e Email) (models.CampaignContent, error) {
	return store(ctx, models.CampaignContent{
		CampaignID: campaignID,
		Channel:    models.Email,
		Variant:    variant,
		Subject:    new(e.Blocks.Subject),
		Preheader:  new(e.Blocks.Preheader),
		BodyText:   new(e.Text),
		BodyHTML:   new(e.HTML),
		Blocks:     new(db.NewJSON(blocksJSON(e.Blocks))),
	})
}

func blocksJSON(b EmailBlocks) json.RawMessage {
	encoded, _ := json.Marshal(b)

	return encoded
}

// BlocksOf decodes the e-mail blocks a stored content keeps.
func BlocksOf(c models.CampaignContent) (EmailBlocks, error) {
	var blocks EmailBlocks
	if c.Blocks == nil {
		return blocks, errors.New("content has no e-mail blocks")
	}

	return blocks, json.Unmarshal(c.Blocks.V, &blocks)
}

// store creates the content, or replaces an existing one with a new version that
// needs approval again.
func store(ctx context.Context, c models.CampaignContent) (models.CampaignContent, error) {
	existing, err := model.Query[models.CampaignContent]().
		WhereEq("campaign_id", c.CampaignID).
		WhereEq("channel", c.Channel).
		WhereEq("variant", c.Variant).
		First(ctx)
	if err != nil {
		var notFound *db.NotFoundError
		if !errors.As(err, &notFound) {
			return models.CampaignContent{}, err
		}
		err = model.Create(ctx, &c)
		return c, err
	}

	err = model.Update(ctx, &existing, db.Values{
		"subject":      c.Subject,
		"preheader":    c.Preheader,
		"body_text":    c.BodyText,
		"body_html":    c.BodyHTML,
		"sms_encoding": c.SMSEncoding,
		"sms_parts":    c.SMSParts,
		"blocks":       c.Blocks,
		"stale":        false,
		"approval":     models.Pending,
		"version":      existing.Version + 1,
	})

	return existing, err
}
