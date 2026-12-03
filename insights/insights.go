// Package insights has Claude read a sent campaign's results and write a summary
// with recommendations for the next campaign (design.md §3, AI Sonuç Özeti). Each
// summary is a new campaign_insights row, kept with the figures it was written from.
package insights

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/activity"
	"app/analytics"
	"app/audit"
	"app/campaigns"
	"app/content"
	"app/llm"
	"app/models"
	"app/planning"
	"app/services"
)

//go:embed prompt.v1.md
var promptV1 string

//go:embed schema.v1.json
var schemaV1 []byte

var (
	Prompt = llm.Prompt{Name: "summary", Version: "v1", System: promptV1}
	Schema = mustSchema(schemaV1)
)

const (
	maxSummary         = 900
	maxHighlight       = 160
	maxTitle           = 80
	maxDetail          = 400
	minItems, maxItems = 2, 4
	// benchmarkDays is how far back the other campaigns are compared.
	benchmarkDays = 90
)

// ErrNotSent rejects a summary of a campaign that has not been sent.
var ErrNotSent = errors.New("only a sent campaign can be summarised")

// Output is what Claude writes.
type Output struct {
	Summary         string                  `json:"summary"`
	Highlights      []string                `json:"highlights"`
	Recommendations []models.Recommendation `json:"recommendations"`
}

// Window is how long after sending the summary is written on its own.
func Window(ctx context.Context) time.Duration {
	return services.From(ctx).SummaryWindow
}

// Remaining is how long until the campaign's window ends; zero once it has, or
// when the campaign has no sending time.
func Remaining(ctx context.Context, id int64) (time.Duration, error) {
	c, err := model.Find[models.Campaign](ctx, id)
	if err != nil || c.SendingStartedAt == nil {
		return 0, err
	}

	return max(c.SendingStartedAt.Add(Window(ctx)).Sub(date.Now(ctx)), 0), nil
}

// MarkSummarizing shows the campaign as being summarised.
func MarkSummarizing(ctx context.Context, id int64) error {
	return setStage(ctx, id, models.StageSummarizing, nil)
}

// RecordFailure keeps a failed summary's error on the campaign.
func RecordFailure(ctx context.Context, id int64, cause error) error {
	activity.Log(ctx, id, models.BySystem, "summary.failed", "Özet yazılamadı: "+cause.Error(), nil)

	return setStage(ctx, id, models.StageSent, new(cause.Error()))
}

func setStage(ctx context.Context, id int64, stage models.Stage, lastError *string) error {
	_, err := model.Query[models.Campaign]().WhereEq("id", id).WhereEq("status", models.Sent).
		Update(ctx, db.Values{"stage": stage, "last_error": lastError})

	return err
}

// Summarize writes a new summary of a sent campaign from its current results.
func Summarize(ctx context.Context, id int64, source models.InsightSource) (models.CampaignInsight, error) {
	c, err := model.Find[models.Campaign](ctx, id)
	if err != nil {
		return models.CampaignInsight{}, err
	}
	if c.Status != models.Sent {
		return models.CampaignInsight{}, ErrNotSent
	}
	if err := MarkSummarizing(ctx, id); err != nil {
		return models.CampaignInsight{}, err
	}

	figures, err := gather(ctx, c)
	if err != nil {
		return models.CampaignInsight{}, err
	}
	out, err := write(ctx, c, figures)
	if err != nil {
		return models.CampaignInsight{}, err
	}

	metrics, err := json.Marshal(figures)
	if err != nil {
		return models.CampaignInsight{}, err
	}
	insight := models.CampaignInsight{
		CampaignID:      id,
		Summary:         out.Summary,
		Highlights:      db.NewJSON(out.Highlights),
		Recommendations: db.NewJSON(out.Recommendations),
		Metrics:         db.NewJSON(json.RawMessage(metrics)),
		Source:          source,
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &insight); err != nil {
			return err
		}
		if err := audit.Record(ctx, audit.Entry{
			EntityType: audit.Campaign, EntityID: id, Action: "summary.written", Actor: models.ByAI,
			Diff: map[string]any{"insight_id": insight.ID, "source": source},
		}); err != nil {
			return err
		}

		return setStage(ctx, id, models.StageSent, nil)
	})
	if err == nil {
		activity.Log(ctx, id, models.ByAI, "summary.written", "Claude sonuçları özetledi.", map[string]any{"source": source})
	}

	return insight, err
}

// write asks Claude for the summary. A campaign that reached no one has nothing to
// interpret, so it gets a fixed note without a call.
func write(ctx context.Context, c models.Campaign, f figures) (Output, error) {
	if f.Results.Total.Sent == 0 {
		return Output{
			Summary:         "Kampanyada sağlayıcıya ulaşan mesaj olmadı; yorumlanacak sonuç yok.",
			Highlights:      []string{},
			Recommendations: []models.Recommendation{},
		}, nil
	}

	request, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return Output{}, err
	}

	return llm.Generate(ctx, services.From(ctx).LLM, llm.Task[Output]{
		Step:       models.StepSummary,
		Prompt:     Prompt,
		Schema:     Schema,
		Messages:   []llm.Message{llm.UserMessage("Campaign results:\n" + string(request))},
		Effort:     llm.Medium,
		MaxTokens:  8_000,
		CampaignID: &c.ID,
		Validate:   Validate,
	})
}

// figures is everything the summary is written from; it is sent to Claude and kept
// on the insight.
type figures struct {
	Today     string           `json:"today"`
	Plan      *planning.Plan   `json:"plan"`
	Content   []sentContent    `json:"content"`
	Results   analytics.Report `json:"results"`
	Benchmark *benchmark       `json:"benchmark"`
	Window    window           `json:"window"`
	Name      string           `json:"campaign_name"`
	SentAt    *time.Time       `json:"sent_at"`
}

type sentContent struct {
	Channel  models.Channel `json:"channel"`
	Variant  models.Variant `json:"variant"`
	Text     string         `json:"text,omitempty"`
	Subject  string         `json:"subject,omitempty"`
	Headline string         `json:"headline,omitempty"`
}

type benchmark struct {
	Campaigns int64              `json:"campaigns"`
	Channels  []analytics.Funnel `json:"channels"`
}

type window struct {
	HoursSinceSending float64 `json:"hours_since_sending"`
	WindowHours       float64 `json:"window_hours"`
	Over              bool    `json:"over"`
}

func gather(ctx context.Context, c models.Campaign) (figures, error) {
	now := date.Now(ctx)
	f := figures{Today: now.Format(time.DateOnly), Name: c.Name, SentAt: c.SentAt}
	if plan, ok := campaigns.PlanOf(c); ok {
		f.Plan = &plan
	}

	report, err := analytics.CampaignReport(ctx, c.ID)
	if err != nil {
		return f, err
	}
	f.Results = report

	channels, count, err := analytics.Benchmark(ctx, c.ID, now.AddDate(0, 0, -benchmarkDays))
	if err != nil {
		return f, err
	}
	if count > 0 {
		f.Benchmark = &benchmark{Campaigns: count, Channels: channels}
	}

	if c.SendingStartedAt != nil {
		since := now.Sub(*c.SendingStartedAt)
		f.Window = window{
			HoursSinceSending: float64(since.Round(6*time.Minute)) / float64(time.Hour),
			WindowHours:       Window(ctx).Hours(),
			Over:              since >= Window(ctx),
		}
	}

	f.Content, err = contentOf(ctx, c.ID)

	return f, err
}

func contentOf(ctx context.Context, campaignID int64) ([]sentContent, error) {
	stored, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", campaignID).
		OrderByDesc("channel").OrderBy("variant").Get(ctx)
	if err != nil {
		return nil, err
	}

	sent := make([]sentContent, 0, len(stored))
	for _, s := range stored {
		item := sentContent{Channel: s.Channel, Variant: s.Variant}
		if s.Channel == models.SMS && s.BodyText != nil {
			item.Text = *s.BodyText
		}
		if blocks, err := content.BlocksOf(s); err == nil && s.Channel == models.Email {
			item.Subject, item.Headline = blocks.Subject, blocks.Headline
		}
		sent = append(sent, item)
	}

	return sent, nil
}

// Validate checks the lengths and counts the schema cannot express.
func Validate(o Output) []string {
	var problems []string
	check := func(field, value string, limit int) {
		switch n := utf8.RuneCountInString(strings.TrimSpace(value)); {
		case n == 0:
			problems = append(problems, field+" is empty")
		case n > limit:
			problems = append(problems, fmt.Sprintf("%s has %d characters; the limit is %d", field, n, limit))
		}
	}

	check("summary", o.Summary, maxSummary)
	if n := len(o.Highlights); n < minItems || n > maxItems {
		problems = append(problems, fmt.Sprintf("highlights has %d items; write %d to %d", n, minItems, maxItems))
	}
	for i, h := range o.Highlights {
		check(fmt.Sprintf("highlights[%d]", i), h, maxHighlight)
	}
	if n := len(o.Recommendations); n < minItems || n > maxItems {
		problems = append(problems, fmt.Sprintf("recommendations has %d items; write %d to %d", n, minItems, maxItems))
	}
	for i, r := range o.Recommendations {
		check(fmt.Sprintf("recommendations[%d].title", i), r.Title, maxTitle)
		check(fmt.Sprintf("recommendations[%d].detail", i), r.Detail, maxDetail)
	}

	return problems
}

func mustSchema(raw []byte) map[string]any {
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		panic(fmt.Sprintf("insights: invalid schema: %v", err))
	}

	return schema
}
