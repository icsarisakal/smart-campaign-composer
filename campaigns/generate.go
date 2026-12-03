package campaigns

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/audit"
	"app/brand"
	"app/content"
	"app/models"
	"app/planning"
	"app/segment"
	"app/services"
	"app/sms"
)

// ErrNeedsAnswers is returned when a regeneration comes back with questions instead
// of a plan; the earlier plan stays.
var ErrNeedsAnswers = errors.New("Claude asked for more information instead of a new plan")

// Plan writes the campaign's plan from its brief and every answer given so far. When
// Claude needs more information, the questions are stored as a new round and the
// result says so. A regeneration (feedback or an existing plan) replaces the plan and
// marks the segment and content built on the old one as stale.
func Plan(ctx context.Context, id int64, feedback string) (planning.Result, error) {
	c, err := find(ctx, id)
	if err != nil {
		return planning.Result{}, err
	}

	previous, regenerating := PlanOf(c)
	input := planning.Input{Brief: c.Brief, Answers: answersOf(c), Today: date.Now(ctx), CampaignID: &c.ID, Feedback: feedback}
	if regenerating {
		input.Previous = &previous
	}

	result, err := planning.Generate(ctx, services.From(ctx).LLM, input)
	if err != nil {
		return planning.Result{}, err
	}

	if result.Status == planning.NeedsClarification {
		if regenerating {
			return result, fmt.Errorf("%w: %s", ErrNeedsAnswers, questionsText(result.Questions))
		}
		rounds := append(RoundsOf(c), Round{Questions: result.Questions, Answers: []planning.Answer{}})
		encoded, err := json.Marshal(rounds)
		if err != nil {
			return result, err
		}

		return result, db.Transaction(ctx, func(ctx context.Context) error {
			if err := model.Update(ctx, &c, db.Values{"clarifications": db.NewJSON(json.RawMessage(encoded)), "stage": models.StageClarifying}); err != nil {
				return err
			}

			return journal(ctx, c.ID, models.ByAI, "plan.questions",
				map[string]any{"round": len(rounds) - 1, "questions": result.Questions},
				fmt.Sprintf("Claude plan için %d soru sordu.", len(result.Questions)))
		})
	}

	return result, savePlan(ctx, &c, *result.Plan, regenerating, models.ByAI, feedback)
}

// savePlan stores a plan written by Claude or edited by the marketer (actor).
func savePlan(ctx context.Context, c *models.Campaign, plan planning.Plan, regenerating bool, actor models.Actor, feedback string) error {
	stored, err := mapOf(plan)
	if err != nil {
		return err
	}
	previous := c.Plan
	version := c.PlanVersion + 1

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, c, db.Values{
			"plan":          db.NewJSON(stored),
			"name":          plan.Name,
			"channels":      db.NewJSON(plan.Channels),
			"ab_test":       plan.ABTest,
			"plan_version":  c.PlanVersion + 1,
			"plan_approval": models.Pending,
			"stage":         models.StageGenerating,
		}); err != nil {
			return err
		}

		action, line, diff := "plan.generated", fmt.Sprintf("Claude planı yazdı (sürüm %d).", version), map[string]any{"plan_version": version}
		if actor == models.ByUser {
			action, line, diff["plan"] = "plan.edited", fmt.Sprintf("Plan elle düzenlendi (sürüm %d).", version), audit.Change(previous, stored)
		}
		if feedback != "" {
			diff["feedback"] = feedback
		}
		if err := journal(ctx, c.ID, actor, action, diff, line); err != nil {
			return err
		}
		if !regenerating {
			return nil
		}

		return markStale(ctx, c)
	})
}

// markStale flags everything built from an earlier plan, so the marketer decides
// when to rebuild it.
func markStale(ctx context.Context, c *models.Campaign) error {
	if c.SegmentID != nil {
		if err := model.Update(ctx, c, db.Values{"segment_stale": true, "segment_approval": models.Pending}); err != nil {
			return err
		}
	}

	_, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", c.ID).
		Update(ctx, db.Values{"stale": true, "approval": models.Pending})

	return err
}

// Segment builds the campaign's segment from the plan's audience description, stores
// it with its preview size, and re-measures the SMS for the new audience.
func Segment(ctx context.Context, id int64, feedback string) error {
	c, plan, err := withPlan(ctx, id)
	if err != nil {
		return err
	}
	catalog, err := segment.Load(ctx)
	if err != nil {
		return err
	}

	input := segment.GenerateInput{
		AudienceDescription: plan.AudienceDescription, Channels: plan.Channels, CampaignID: &c.ID, Feedback: feedback,
	}
	if previous, err := DefinitionOf(ctx, c); err == nil {
		input.Previous = &previous
	}

	def, err := segment.Generate(ctx, services.From(ctx).LLM, catalog, input)
	if err != nil {
		return err
	}

	return storeSegment(ctx, &c, plan, catalog, def, models.ByAI, feedback)
}

// storeSegment stores a definition written by Claude or edited by the marketer
// (actor).
func storeSegment(ctx context.Context, c *models.Campaign, plan planning.Plan, catalog segment.Catalog, def segment.Definition, actor models.Actor, feedback string) error {
	stored, err := mapOf(def)
	if err != nil {
		return err
	}

	var previous any
	s := models.Segment{Name: plan.Name, Definition: db.NewJSON(stored)}
	if c.SegmentID != nil {
		if s, err = model.Find[models.Segment](ctx, *c.SegmentID); err != nil {
			return err
		}
		previous = s.Definition.V
		err = model.Update(ctx, &s, db.Values{"name": plan.Name, "definition": db.NewJSON(stored)})
	} else {
		err = model.Create(ctx, &s)
	}
	if err != nil {
		return err
	}
	if _, err := segment.Refresh(ctx, &s); err != nil {
		return err
	}

	if err := model.Update(ctx, c, db.Values{"segment_id": s.ID, "segment_approval": models.Pending, "segment_stale": false}); err != nil {
		return err
	}

	reachable := int64(0)
	if s.EstimatedSize != nil {
		reachable = *s.EstimatedSize
	}
	action, diff := "segment.generated", map[string]any{"segment_id": s.ID, "reachable": reachable}
	line := fmt.Sprintf("Claude segmenti yazdı: %d ulaşılabilir kişi.", reachable)
	if actor == models.ByUser {
		action, diff["definition"] = "segment.edited", audit.Change(previous, stored)
		line = fmt.Sprintf("Segment elle düzenlendi: %d ulaşılabilir kişi.", reachable)
	}
	if feedback != "" {
		diff["feedback"] = feedback
	}
	if err := journal(ctx, c.ID, actor, action, diff, line); err != nil {
		return err
	}

	return remeasureSMS(ctx, c, catalog, def)
}

// remeasureSMS updates the stored SMS size for a new audience; a message that no
// longer fits is marked stale.
func remeasureSMS(ctx context.Context, c *models.Campaign, catalog segment.Catalog, def segment.Definition) error {
	stored, err := contentFor(ctx, c.ID, PartSMS)
	if err != nil || stored == nil || stored.BodyText == nil {
		return err
	}
	b, err := brand.Load(ctx)
	if err != nil {
		return err
	}
	names, err := segment.FirstNames(ctx, catalog, def, models.SMS)
	if err != nil {
		return err
	}

	info := content.MeasureSMS(*stored.BodyText, b.SMSOptOut, sms.AudienceOf(names)).Info
	values := db.Values{"sms_encoding": info.Encoding, "sms_parts": info.Parts}
	if info.Parts > content.MaxSMSParts {
		values["stale"] = true
		values["approval"] = models.Pending
	}

	return model.Update(ctx, stored, values)
}

// SMS writes the campaign's SMS for its segment's audience.
func SMS(ctx context.Context, id int64, feedback string) error {
	c, plan, err := withPlan(ctx, id)
	if err != nil {
		return err
	}
	b, err := brand.Load(ctx)
	if err != nil {
		return err
	}
	audience, err := smsAudience(ctx, c)
	if err != nil {
		return err
	}

	input := content.SMSInput{
		Input:    content.Input{Plan: plan, Brand: b, CampaignID: &c.ID, Feedback: feedback},
		Audience: audience,
	}
	if previous, err := contentFor(ctx, c.ID, PartSMS); err == nil && previous != nil && previous.BodyText != nil {
		input.Previous = *previous.BodyText
	}

	message, err := content.GenerateSMS(ctx, services.From(ctx).LLM, input)
	if err != nil {
		return err
	}

	return storeSMS(ctx, c.ID, message, models.ByAI, feedback)
}

// storeSMS stores an SMS written by Claude or edited by the marketer (actor).
func storeSMS(ctx context.Context, campaignID int64, message content.SMS, actor models.Actor, feedback string) error {
	previous, err := contentFor(ctx, campaignID, PartSMS)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		stored, err := content.StoreSMS(ctx, campaignID, message)
		if err != nil {
			return err
		}
		var old *string
		if previous != nil {
			old = previous.BodyText
		}

		return journalContent(ctx, campaignID, PartSMS, stored.Version, actor, feedback, audit.Change(old, message.Body))
	})
}

// journalContent records a content part written by Claude or edited by the marketer.
func journalContent(ctx context.Context, campaignID int64, part Part, version int64, actor models.Actor, feedback string, change map[string]any) error {
	action, diff := "content.generated", map[string]any{"part": part, "version": version}
	line := fmt.Sprintf("Claude %s içeriğini yazdı (sürüm %d).", label(part), version)
	if actor == models.ByUser {
		action, diff["content"] = "content.edited", change
		line = fmt.Sprintf("%s içeriği elle düzenlendi (sürüm %d).", label(part), version)
	}
	if feedback != "" {
		diff["feedback"] = feedback
	}

	return journal(ctx, campaignID, actor, action, diff, line)
}

func smsAudience(ctx context.Context, c models.Campaign) (sms.Audience, error) {
	def, err := DefinitionOf(ctx, c)
	if err != nil {
		return sms.Audience{}, err
	}
	catalog, err := segment.Load(ctx)
	if err != nil {
		return sms.Audience{}, err
	}
	names, err := segment.FirstNames(ctx, catalog, def, models.SMS)

	return sms.AudienceOf(names), err
}

// Email writes one e-mail variant and renders it into the campaign's theme. Variant B
// must use another subject than A.
func Email(ctx context.Context, id int64, variant models.Variant, feedback string) error {
	c, plan, err := withPlan(ctx, id)
	if err != nil {
		return err
	}
	b, err := brand.Load(ctx)
	if err != nil {
		return err
	}

	part, other := PartEmailA, PartEmailB
	if variant == models.VariantB {
		part, other = PartEmailB, PartEmailA
	}
	input := content.EmailInput{
		Input:   content.Input{Plan: plan, Brand: b, CampaignID: &c.ID, Feedback: feedback},
		Variant: variant,
	}
	if sibling, err := contentFor(ctx, c.ID, other); err == nil && sibling != nil && sibling.Subject != nil {
		input.AvoidSubject = *sibling.Subject
	}
	if previous, err := contentFor(ctx, c.ID, part); err == nil && previous != nil {
		if blocks, err := content.BlocksOf(*previous); err == nil {
			input.Previous = &blocks
		}
	}

	blocks, err := content.GenerateEmail(ctx, services.From(ctx).LLM, input)
	if err != nil {
		return err
	}

	return storeEmail(ctx, c, b, variant, blocks, models.ByAI, feedback)
}

// storeEmail renders and stores an e-mail variant written by Claude or edited by the
// marketer (actor).
func storeEmail(ctx context.Context, c models.Campaign, b brand.Settings, variant models.Variant, blocks content.EmailBlocks, actor models.Actor, feedback string) error {
	t, err := themeOf(ctx, c)
	if err != nil {
		return err
	}
	email, err := content.RenderEmail(ctx, t, b, blocks)
	if err != nil {
		return err
	}
	part := PartEmailA
	if variant == models.VariantB {
		part = PartEmailB
	}
	previous, err := contentFor(ctx, c.ID, part)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		stored, err := content.StoreEmail(ctx, c.ID, variant, email)
		if err != nil {
			return err
		}
		var old any
		if previous != nil {
			if blocks, err := content.BlocksOf(*previous); err == nil {
				old = blocks
			}
		}

		return journalContent(ctx, c.ID, part, stored.Version, actor, feedback, audit.Change(old, blocks))
	})
}

func themeOf(ctx context.Context, c models.Campaign) (models.BrandTheme, error) {
	if c.BrandThemeID != nil {
		return model.Find[models.BrandTheme](ctx, *c.BrandThemeID)
	}

	return content.DefaultTheme(ctx)
}

func withPlan(ctx context.Context, id int64) (models.Campaign, planning.Plan, error) {
	c, err := find(ctx, id)
	if err != nil {
		return c, planning.Plan{}, err
	}
	plan, ok := PlanOf(c)
	if !ok {
		return c, plan, errors.New("the campaign has no plan yet")
	}

	return c, plan, nil
}

// DefinitionOf returns the campaign's segment definition.
func DefinitionOf(ctx context.Context, c models.Campaign) (segment.Definition, error) {
	if c.SegmentID == nil {
		return segment.Definition{}, errors.New("the campaign has no segment yet")
	}
	s, err := model.Find[models.Segment](ctx, *c.SegmentID)
	if err != nil {
		return segment.Definition{}, err
	}
	encoded, err := json.Marshal(s.Definition.V)
	if err != nil {
		return segment.Definition{}, err
	}

	return segment.Parse(encoded)
}

func questionsText(questions []planning.Question) string {
	texts := make([]string, 0, len(questions))
	for _, q := range questions {
		texts = append(texts, q.Question)
	}

	return strings.Join(texts, " ")
}
