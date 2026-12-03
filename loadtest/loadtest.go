// Package loadtest builds a campaign that is ready to send without asking Claude, so
// the send path can be measured at volume: a fixed plan, a segment of every customer
// (or a few cities) with no frequency cap, approved content, and the campaign's send
// driven step by step as the workflow's Faz 4 would.
package loadtest

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/brand"
	"app/campaigns"
	"app/content"
	"app/models"
	"app/planning"
	"app/segment"
	"app/sms"
)

// Options say what the campaign reaches.
type Options struct {
	Channels []models.Channel
	// Cities limits the segment; empty reaches every customer.
	Cities []string
	// ABTest splits e-mail recipients between two variants.
	ABTest bool
}

// Prepare creates the campaign, approves every part and schedules it for now.
func Prepare(ctx context.Context, o Options) (models.Campaign, error) {
	if len(o.Channels) == 0 {
		return models.Campaign{}, fmt.Errorf("choose at least one channel")
	}
	abTest := o.ABTest && slices.Contains(o.Channels, models.Email)

	c, err := campaigns.Create(ctx, "Yük testi: Claude'suz hazırlanmış kampanya.")
	if err != nil {
		return c, err
	}

	plan := planning.Plan{
		Name: fmt.Sprintf("Yük testi #%d", c.ID), Objective: "Gönderim hattını hacimle ölçmek",
		Channels: o.Channels, AudienceDescription: "Yük testi kitlesi", KeyMessage: "Hafta sonuna özel %10 indirim",
		Tone: "sade", ABTest: abTest, Language: "tr", Constraints: []string{},
	}
	def := definition(o)
	b, err := brand.Load(ctx)
	if err != nil {
		return c, err
	}
	theme, err := content.DefaultTheme(ctx)
	if err != nil {
		return c, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		s := models.Segment{Name: plan.Name, Definition: db.NewJSON(mapOf(def))}
		if err := model.Create(ctx, &s); err != nil {
			return err
		}
		if _, err := segment.Refresh(ctx, &s); err != nil {
			return err
		}

		if slices.Contains(o.Channels, models.SMS) {
			body := "{{ad}}, hafta sonuna özel %10 indirim seni bekliyor! Kod: YUK10"
			if _, err := content.StoreSMS(ctx, c.ID, content.MeasureSMS(body, b.SMSOptOut, sms.Audience{})); err != nil {
				return err
			}
		}
		if slices.Contains(o.Channels, models.Email) {
			variants := []models.Variant{models.VariantA}
			if abTest {
				variants = append(variants, models.VariantB)
			}
			for _, v := range variants {
				blocks := content.EmailBlocks{
					Subject: "Hafta sonuna özel %10 indirim (" + string(v) + ")", Preheader: "YUK10 koduyla pazar gecesine kadar",
					Headline: "{{ad}}, hafta sonu fırsatı", Paragraphs: []string{"Bütün kategorilerde %10 indirim.", "Kod: YUK10"},
					CTA: content.CTA{Label: "Alışverişe başla", URL: b.SiteURL},
				}
				email, err := content.RenderEmail(ctx, theme, b, blocks)
				if err != nil {
					return err
				}
				if _, err := content.StoreEmail(ctx, c.ID, v, email); err != nil {
					return err
				}
			}
		}
		if _, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", c.ID).
			Update(ctx, db.Values{"approval": models.Approved}); err != nil {
			return err
		}

		now := date.Now(ctx)
		return model.Update(ctx, &c, db.Values{
			"name": plan.Name, "plan": db.NewJSON(mapOf(plan)), "channels": db.NewJSON(plan.Channels), "ab_test": abTest,
			"plan_version": 1, "plan_approval": models.Approved, "segment_id": s.ID, "segment_approval": models.Approved,
			"status": models.Scheduled, "stage": models.StageScheduled, "scheduled_at": now,
		})
	})

	return c, err
}

func definition(o Options) segment.Definition {
	condition := segment.Condition{Field: "signup_days_ago", Operator: segment.Gte, Value: json.RawMessage("0")}
	if len(o.Cities) > 0 {
		cities, _ := json.Marshal(o.Cities)
		condition = segment.Condition{Field: "city", Operator: segment.In, Value: cities}
	}

	return segment.Definition{
		Version: segment.Version, Channels: o.Channels, Match: segment.All,
		Conditions: []segment.Condition{condition}, Events: []segment.EventCondition{},
		Exclude: segment.Exclude{NoConsent: true, FreqCapDays: 0},
	}
}

func mapOf(v any) map[string]any {
	encoded, _ := json.Marshal(v)
	var m map[string]any
	_ = json.Unmarshal(encoded, &m)

	return m
}
