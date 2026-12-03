package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/date"

	"app/brand"
	"app/content"
	"app/models"
	"app/planning"
	"app/segment"
	"app/services"
	"app/sms"
)

// ContentGenerate runs a brief through planning, segmentation and content writing,
// the way the campaign workflow will, and prints the result. E-mails are written to
// storage/app/private/previews to open in a browser.
type ContentGenerate struct{}

func (*ContentGenerate) Name() string { return "content:generate" }
func (*ContentGenerate) Description() string {
	return "Plan a brief, build its segment and write its SMS and e-mail with Claude"
}

func (*ContentGenerate) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "BRIEF", Description: "The campaign request", Required: true, Many: true}}
}

func (*ContentGenerate) Run(ctx context.Context, c *console.Console) error {
	service := services.From(ctx).LLM
	b, err := brand.Load(ctx)
	if err != nil {
		return err
	}

	c.Info("Planning...")
	result, err := planning.Generate(ctx, service, planning.Input{Brief: strings.Join(c.Args, " "), Today: date.Now(ctx)})
	if err != nil {
		return err
	}
	if result.Status != planning.Ready {
		for _, q := range result.Questions {
			c.Warn(q.Question)
		}
		return fmt.Errorf("the brief needs clarification")
	}
	plan := *result.Plan
	c.Linef("Plan: %s · channels %v · A/B %v", plan.Name, plan.Channels, plan.ABTest)

	c.Info("Building the segment...")
	catalog, err := segment.Load(ctx)
	if err != nil {
		return err
	}
	def, err := segment.Generate(ctx, service, catalog, segment.GenerateInput{
		AudienceDescription: plan.AudienceDescription, Channels: plan.Channels,
	})
	if err != nil {
		return err
	}
	preview, err := segment.Run(ctx, catalog, def)
	if err != nil {
		return err
	}
	c.Linef("Segment: %d matched, %d reachable", preview.TotalMatched, preview.Reachable)

	input := content.Input{Plan: plan, Brand: b}
	for _, ch := range plan.Channels {
		switch ch {
		case models.SMS:
			names, err := segment.FirstNames(ctx, catalog, def, models.SMS)
			if err != nil {
				return err
			}
			c.Info("Writing the SMS...")
			message, err := content.GenerateSMS(ctx, service, content.SMSInput{Input: input, Audience: sms.AudienceOf(names)})
			if err != nil {
				return err
			}
			c.Note("SMS · "+message.Info.Describe(), message.Message)

		case models.Email:
			if err := writeEmails(ctx, c, input); err != nil {
				return err
			}
		}
	}

	return nil
}

func writeEmails(ctx context.Context, c *console.Console, input content.Input) error {
	t, err := content.DefaultTheme(ctx)
	if err != nil {
		return err
	}

	variants := []models.Variant{models.VariantA}
	if input.Plan.ABTest {
		variants = append(variants, models.VariantB)
	}

	avoid := ""
	for _, v := range variants {
		c.Infof("Writing e-mail variant %s...", v)
		blocks, err := content.GenerateEmail(ctx, services.From(ctx).LLM, content.EmailInput{Input: input, Variant: v, AvoidSubject: avoid})
		if err != nil {
			return err
		}
		avoid = blocks.Subject

		email, err := content.RenderEmail(ctx, t, input.Brand, blocks)
		if err != nil {
			return err
		}
		dir := filepath.Join("storage", "app", "private", "previews")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		path := filepath.Join(dir, fmt.Sprintf("email-%d-%s.html", date.Now(ctx).Unix(), v))
		if err := os.WriteFile(path, []byte(email.HTML), 0o644); err != nil {
			return err
		}
		c.Note(fmt.Sprintf("E-mail %s · %s", v, blocks.Subject), email.Text+"\nHTML: "+path)
	}

	return nil
}
