// Package campaigns holds what a campaign's workflow and its review screen do to it:
// generating each part with Claude, recording approvals and edits, and moving it
// between draft and scheduled. Each function takes the campaign's ID and reads the
// row itself, so a workflow step can call it with nothing but its context.
package campaigns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/content"
	"app/models"
	"app/planning"
)

// Part is one approvable piece of a campaign.
type Part string

const (
	PartPlan    Part = "plan"
	PartSegment Part = "segment"
	PartSMS     Part = "sms"
	PartEmailA  Part = "email.A"
	PartEmailB  Part = "email.B"
)

var (
	// ErrLocked rejects edits to a campaign that is not a draft.
	ErrLocked = errors.New("the campaign is scheduled or finished; revert it to draft to change it")
	// ErrBusy rejects edits while Claude is still writing the campaign.
	ErrBusy = errors.New("the campaign is being generated; wait until it is ready for review")
	// ErrSendingStarted rejects reverting a campaign whose messages are going out.
	ErrSendingStarted = errors.New("sending has started; the campaign can only be cancelled")
)

// Round is one clarification exchange: Claude's questions and the marketer's answers.
type Round struct {
	Questions []planning.Question `json:"questions"`
	Answers   []planning.Answer   `json:"answers"`
}

// Create stores a new draft for brief, using the default theme for its e-mails.
func Create(ctx context.Context, brief string) (models.Campaign, error) {
	t, err := content.DefaultTheme(ctx)
	if err != nil {
		return models.Campaign{}, err
	}

	c := models.Campaign{
		Name:         "Yeni kampanya",
		Brief:        brief,
		Channels:     db.NewJSON([]models.Channel{}),
		BrandThemeID: &t.ID,
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &c); err != nil {
			return err
		}

		return journal(ctx, c.ID, models.ByUser, "created", map[string]any{"brief": brief}, "Kampanya brief'ten oluşturuldu.")
	})

	return c, err
}

func find(ctx context.Context, id int64) (models.Campaign, error) {
	return model.Find[models.Campaign](ctx, id)
}

// PlanOf decodes the campaign's plan; ok is false before the first plan.
func PlanOf(c models.Campaign) (planning.Plan, bool) {
	if c.Plan == nil {
		return planning.Plan{}, false
	}
	encoded, err := json.Marshal(c.Plan.V)
	if err != nil {
		return planning.Plan{}, false
	}
	var plan planning.Plan
	if json.Unmarshal(encoded, &plan) != nil {
		return planning.Plan{}, false
	}

	return plan, true
}

// RoundsOf decodes the campaign's clarification rounds.
func RoundsOf(c models.Campaign) []Round {
	var rounds []Round
	if len(c.Clarifications.V) > 0 {
		_ = json.Unmarshal(c.Clarifications.V, &rounds)
	}

	return rounds
}

func answersOf(c models.Campaign) []planning.Answer {
	var answers []planning.Answer
	for _, r := range RoundsOf(c) {
		answers = append(answers, r.Answers...)
	}

	return answers
}

// ContentParts are the content pieces the plan needs: SMS, and e-mail A plus B when
// the plan runs an A/B test.
func ContentParts(plan planning.Plan) []Part {
	var parts []Part
	if slices.Contains(plan.Channels, models.SMS) {
		parts = append(parts, PartSMS)
	}
	if slices.Contains(plan.Channels, models.Email) {
		parts = append(parts, PartEmailA)
		if plan.ABTest {
			parts = append(parts, PartEmailB)
		}
	}

	return parts
}

// ChannelOf returns the channel and variant a content part is stored under.
func (p Part) ChannelOf() (models.Channel, models.Variant, bool) {
	switch p {
	case PartSMS:
		return models.SMS, models.VariantA, true
	case PartEmailA:
		return models.Email, models.VariantA, true
	case PartEmailB:
		return models.Email, models.VariantB, true
	}

	return "", "", false
}

// PartOf names the part a stored content is.
func PartOf(c models.CampaignContent) Part {
	if c.Channel == models.SMS {
		return PartSMS
	}

	return Part(fmt.Sprintf("email.%s", c.Variant))
}

func contents(ctx context.Context, campaignID int64) ([]models.CampaignContent, error) {
	return model.Query[models.CampaignContent]().WhereEq("campaign_id", campaignID).OrderBy("id").Get(ctx)
}

func contentFor(ctx context.Context, campaignID int64, part Part) (*models.CampaignContent, error) {
	channel, variant, ok := part.ChannelOf()
	if !ok {
		return nil, fmt.Errorf("%q is not a content part", part)
	}

	c, err := model.Query[models.CampaignContent]().
		WhereEq("campaign_id", campaignID).WhereEq("channel", channel).WhereEq("variant", variant).
		First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &c, nil
}

// editable loads a campaign the marketer may change: a draft that Claude is not
// writing at the moment.
func editable(ctx context.Context, id int64) (models.Campaign, error) {
	c, err := find(ctx, id)
	if err != nil {
		return c, err
	}
	switch {
	case c.Status != models.Draft:
		return c, ErrLocked
	case c.Stage == models.StageGenerating || c.Stage == models.StageClarifying:
		return c, ErrBusy
	}

	return c, nil
}

func mapOf(v any) (map[string]any, error) {
	encoded, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var m map[string]any

	return m, json.Unmarshal(encoded, &m)
}

// Explain turns the errors a marketer can act on into a message for the screen.
func Explain(err error) (string, bool) {
	switch {
	case errors.Is(err, ErrLocked):
		return "Kampanya planlandı ya da bitti; değiştirmek için önce taslağa geri alın.", true
	case errors.Is(err, ErrBusy):
		return "Claude kampanyayı yazıyor; bitince tekrar deneyin.", true
	case errors.Is(err, ErrSendingStarted):
		return "Gönderim başladı; kampanya taslağa alınamaz, yalnızca iptal edilebilir.", true
	case errors.Is(err, ErrNoQuestions):
		return "Kampanyanın cevap bekleyen sorusu yok.", true
	}

	return "", false
}
