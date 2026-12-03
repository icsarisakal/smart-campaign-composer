package commands

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/models"
	"app/segment"
	"app/services"
)

// SegmentGenerate turns an audience description into a segment definition with Claude
// and previews it, to try the segment prompt against the real model and data.
type SegmentGenerate struct {
	channels string
}

func (*SegmentGenerate) Name() string { return "segment:generate" }
func (*SegmentGenerate) Description() string {
	return "Build a segment from an audience description with Claude and preview it"
}

func (s *SegmentGenerate) Flags(flags *flag.FlagSet) {
	flags.StringVar(&s.channels, "channels", "sms", "Comma-separated channels: sms, email")
}

func (*SegmentGenerate) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "AUDIENCE", Description: "Who should receive the campaign", Required: true, Many: true}}
}

func (s *SegmentGenerate) Run(ctx context.Context, c *console.Console) error {
	var channels []models.Channel
	for _, ch := range strings.Split(s.channels, ",") {
		channels = append(channels, models.Channel(strings.TrimSpace(ch)))
	}

	catalog, err := segment.Load(ctx)
	if err != nil {
		return err
	}

	c.Info("Asking Claude for a segment...")
	def, err := segment.Generate(ctx, services.From(ctx).LLM, catalog, segment.GenerateInput{
		AudienceDescription: strings.Join(c.Args, " "),
		Channels:            channels,
	})
	if err != nil {
		return err
	}
	encoded, err := json.MarshalIndent(def, "", "  ")
	if err != nil {
		return err
	}
	c.Line(string(encoded))

	preview, err := segment.Run(ctx, catalog, def)
	if err != nil {
		return err
	}
	c.Table([]string{"Matched", "Reachable", "SMS", "E-mail", "No consent", "Frequency cap"}, [][]string{{
		fmt.Sprint(preview.TotalMatched), fmt.Sprint(preview.Reachable), count(preview.ReachableSMS),
		count(preview.ReachableEmail), fmt.Sprint(preview.ExcludedNoConsent), fmt.Sprint(preview.ExcludedFreqCap),
	}})
	for _, w := range preview.Warnings {
		c.Warn(w)
	}

	return nil
}

func count(n *int64) string {
	if n == nil {
		return "-"
	}

	return fmt.Sprint(*n)
}
