package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.opentelemetry.io/otel/codes"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/tracing"

	"app/metrics"
	"app/models"
)

// MaxAttempts is the first call plus two corrections.
const MaxAttempts = 3

// Prompt is a versioned system prompt. Its ID, such as "plan@v1", is stored on every
// ai_generations row, so the prompt text itself is not.
type Prompt struct {
	Name    string
	Version string
	System  string
}

func (p Prompt) ID() string {
	return p.Name + "@" + p.Version
}

// Task describes one structured generation. Validate returns the business-rule problems
// of an output; the schema already guarantees its shape.
type Task[T any] struct {
	Step       models.GenerationStep
	Prompt     Prompt
	Schema     map[string]any
	Messages   []Message
	Effort     Effort
	MaxTokens  int64
	CampaignID *int64
	Validate   func(T) []string
}

// Generate runs task on the model chosen in Settings and returns an output that passed
// Validate. A rule violation is sent back to Claude with the list of problems, up to
// MaxAttempts calls in all. A refusal or an outage that outlasts the SDK's retries is
// tried once on the fallback model, which then serves the remaining attempts. Every
// call is written to ai_generations.
func Generate[T any](ctx context.Context, service *Service, task Task[T]) (T, error) {
	var zero T

	settings, err := service.Settings(ctx)
	if err != nil {
		return zero, err
	}

	ctx, span := tracing.Start(ctx, "llm "+string(task.Step), "llm.prompt", task.Prompt.ID())
	defer span.End()

	current := settings.Model
	messages := task.Messages
	var problems []string
	for attempt := 1; attempt <= MaxAttempts; attempt++ {
		response, err := call(ctx, service.Client, task, current, messages, attempt)
		if err != nil && shouldFallBack(err) && settings.Fallback != "" && settings.Fallback != current {
			slog.WarnContext(ctx, "LLM falling back to another model.", "step", task.Step, "from", current, "to", settings.Fallback, "error", err)
			current = settings.Fallback
			response, err = call(ctx, service.Client, task, current, messages, attempt)
		}
		if err != nil {
			span.SetStatus(codes.Error, err.Error())
			return zero, err
		}

		var output T
		problems = decode(response.Output, &output, task.Validate)
		if err := record(ctx, task, attempt, response, messages, problems, nil); err != nil {
			return zero, err
		}
		if len(problems) == 0 {
			return output, nil
		}

		messages = append(messages,
			Message{Role: Assistant, Text: string(response.Output), Turn: response.Turn},
			UserMessage(correction(problems)),
		)
	}

	invalid := &InvalidOutputError{Problems: problems}
	span.SetStatus(codes.Error, invalid.Error())

	return zero, invalid
}

func call[T any](ctx context.Context, client Client, task Task[T], model Model, messages []Message, attempt int) (Response, error) {
	started := time.Now()
	response, err := client.Complete(ctx, Request{
		Prompt:    task.Prompt.ID(),
		Model:     model,
		System:    task.Prompt.System,
		Messages:  messages,
		Schema:    task.Schema,
		Effort:    task.Effort,
		MaxTokens: task.MaxTokens,
	})
	if response.Model == "" {
		response.Model = model
	}
	response.Latency = time.Since(started)

	slog.InfoContext(ctx, "LLM call finished.",
		"step", task.Step, "prompt", task.Prompt.ID(), "model", response.Model, "attempt", attempt,
		"input_tokens", response.Usage.InputTokens, "output_tokens", response.Usage.OutputTokens,
		"cache_read_tokens", response.Usage.CacheReadTokens, "cost_usd", Cost(response.Model, response.Usage).String(),
		"latency_ms", response.Latency.Milliseconds(), "failed", err != nil,
	)

	if err != nil {
		if recordErr := record(ctx, task, attempt, response, messages, nil, err); recordErr != nil {
			return response, errors.Join(err, recordErr)
		}
	}

	return response, err
}

func decode[T any](raw json.RawMessage, output *T, validate func(T) []string) []string {
	if err := json.Unmarshal(raw, output); err != nil {
		return []string{"The output is not valid JSON for the schema: " + err.Error()}
	}
	if validate == nil {
		return nil
	}

	return validate(*output)
}

func correction(problems []string) string {
	var b strings.Builder
	b.WriteString("Your previous output broke these rules:\n")
	for _, problem := range problems {
		b.WriteString("- " + problem + "\n")
	}
	b.WriteString("Fix every problem and return the complete output again.")

	return b.String()
}

func record[T any](ctx context.Context, task Task[T], attempt int, response Response, messages []Message, problems []string, callErr error) error {
	status := models.GenerationSucceeded
	var errorText *string
	switch {
	case callErr != nil:
		status = models.GenerationFailed
		errorText = new(callErr.Error())
	case len(problems) > 0:
		status = models.GenerationInvalid
		errorText = new(strings.Join(problems, "\n"))
	}
	observe(task.Step, response, status)

	generation := models.AIGeneration{
		CampaignID:       task.CampaignID,
		Step:             task.Step,
		Attempt:          int64(attempt),
		PromptVersion:    task.Prompt.ID(),
		Model:            string(response.Model),
		Request:          db.NewJSON(requestRecord(task, messages)),
		InputTokens:      response.Usage.InputTokens,
		OutputTokens:     response.Usage.OutputTokens,
		CacheReadTokens:  response.Usage.CacheReadTokens,
		CacheWriteTokens: response.Usage.CacheWriteTokens,
		CostUSD:          Cost(response.Model, response.Usage),
		LatencyMS:        new(response.Latency.Milliseconds()),
		Status:           status,
		Error:            errorText,
	}
	if len(response.Output) > 0 {
		var output map[string]any
		if json.Unmarshal(response.Output, &output) == nil {
			generation.Response = new(db.NewJSON(output))
		}
	}

	if err := model.Create(ctx, &generation); err != nil {
		return fmt.Errorf("record ai generation: %w", err)
	}

	return nil
}

// requestRecord keeps what is needed to replay or audit a call: the conversation text,
// not the system prompt (known from the prompt ID) or thinking blocks.
func requestRecord[T any](task Task[T], messages []Message) map[string]any {
	turns := make([]map[string]string, 0, len(messages))
	for _, m := range messages {
		turns = append(turns, map[string]string{"role": string(m.Role), "text": m.Text})
	}

	return map[string]any{
		"messages":   turns,
		"effort":     task.Effort,
		"max_tokens": task.MaxTokens,
	}
}

// Revision is the text a regeneration adds to its request: the previous output and
// what the marketer wants changed. It is empty when there is neither.
func Revision(previous any, feedback string) string {
	var b strings.Builder
	if previous != nil {
		encoded, err := json.MarshalIndent(previous, "", "  ")
		if err == nil {
			b.WriteString("\n\nYour previous version:\n" + string(encoded))
		}
	}
	if strings.TrimSpace(feedback) != "" {
		b.WriteString("\n\nThe marketer's feedback, which this version must address:\n" + strings.TrimSpace(feedback))
	}

	return b.String()
}

// observe counts a call in the process's metrics.
func observe(step models.GenerationStep, response Response, status models.GenerationStatus) {
	model := string(response.Model)
	metrics.LLMRequests.WithLabelValues(string(step), model, string(status)).Inc()
	metrics.LLMDuration.WithLabelValues(string(step), model).Observe(response.Latency.Seconds())
	metrics.LLMTokens.WithLabelValues(model, "input").Add(float64(response.Usage.InputTokens))
	metrics.LLMTokens.WithLabelValues(model, "output").Add(float64(response.Usage.OutputTokens))
	metrics.LLMTokens.WithLabelValues(model, "cache_read").Add(float64(response.Usage.CacheReadTokens))
	metrics.LLMTokens.WithLabelValues(model, "cache_write").Add(float64(response.Usage.CacheWriteTokens))
	metrics.LLMCost.WithLabelValues(model).Add(Cost(response.Model, response.Usage).Float64())
}
