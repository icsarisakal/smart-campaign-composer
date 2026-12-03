// Package planning turns a marketer's campaign brief into a structured campaign plan,
// or into clarification questions when the brief is missing something essential.
package planning

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"app/llm"
	"app/models"
)

//go:embed prompt.v1.md
var promptV1 string

//go:embed schema.v1.json
var schemaV1 []byte

var (
	Prompt = llm.Prompt{Name: "plan", Version: "v1", System: promptV1}
	Schema = mustSchema(schemaV1)
)

type Status string

const (
	Ready              Status = "ready"
	NeedsClarification Status = "needs_clarification"
)

type Result struct {
	Status    Status     `json:"status"`
	Questions []Question `json:"questions"`
	Plan      *Plan      `json:"plan"`
}

type Question struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Reason   string `json:"reason"`
}

type Plan struct {
	Name                string           `json:"name"`
	Objective           string           `json:"objective"`
	Channels            []models.Channel `json:"channels"`
	AudienceDescription string           `json:"audience_description"`
	KeyMessage          string           `json:"key_message"`
	Tone                string           `json:"tone"`
	Offer               *string          `json:"offer"`
	TimingHint          *string          `json:"timing_hint"`
	ABTest              bool             `json:"ab_test"`
	Language            string           `json:"language"`
	Constraints         []string         `json:"constraints"`
}

// Answer is the marketer's reply to one clarification question.
type Answer struct {
	QuestionID string `json:"question_id"`
	Question   string `json:"question"`
	Answer     string `json:"answer"`
}

type Input struct {
	Brief      string
	Answers    []Answer
	Today      time.Time
	CampaignID *int64
	// Previous and Feedback turn the call into a regeneration of an earlier plan.
	Previous *Plan
	Feedback string
}

const maxQuestions = 3

func Generate(ctx context.Context, service *llm.Service, input Input) (Result, error) {
	return llm.Generate(ctx, service, llm.Task[Result]{
		Step:       models.StepPlan,
		Prompt:     Prompt,
		Schema:     Schema,
		Messages:   []llm.Message{llm.UserMessage(request(input))},
		Effort:     llm.Medium,
		MaxTokens:  16_000,
		CampaignID: input.CampaignID,
		Validate:   Validate,
	})
}

// request keeps the date and the brief in the user turn, so the system prompt stays
// identical across calls and cacheable.
func request(input Input) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Today is %s.\n\nCampaign request:\n%s\n", input.Today.Format(time.DateOnly), input.Brief)
	if len(input.Answers) > 0 {
		b.WriteString("\nAnswers to your earlier questions:\n")
		for _, a := range input.Answers {
			fmt.Fprintf(&b, "- %s (%s): %s\n", a.Question, a.QuestionID, a.Answer)
		}
	}
	if input.Previous != nil {
		b.WriteString(llm.Revision(input.Previous, input.Feedback))
	} else if input.Feedback != "" {
		b.WriteString(llm.Revision(nil, input.Feedback))
	}

	return b.String()
}

// Validate checks the rules the schema cannot express.
func Validate(r Result) []string {
	switch r.Status {
	case Ready:
		return validateReady(r)
	case NeedsClarification:
		return validateQuestions(r)
	}

	return []string{fmt.Sprintf("status must be %q or %q", Ready, NeedsClarification)}
}

func validateReady(r Result) []string {
	var problems []string
	if len(r.Questions) > 0 {
		problems = append(problems, `questions must be an empty array when status is "ready"`)
	}
	if r.Plan == nil {
		return append(problems, `plan is required when status is "ready"`)
	}

	p := r.Plan
	for field, value := range map[string]string{
		"name": p.Name, "objective": p.Objective, "audience_description": p.AudienceDescription,
		"key_message": p.KeyMessage, "tone": p.Tone,
	} {
		if strings.TrimSpace(value) == "" {
			problems = append(problems, "plan."+field+" must not be empty")
		}
	}

	switch {
	case len(p.Channels) == 0:
		problems = append(problems, "plan.channels must list at least one channel")
	case len(p.Channels) != len(uniq(p.Channels)):
		problems = append(problems, "plan.channels must not repeat a channel")
	}
	if p.ABTest && !slices.Contains(p.Channels, models.Email) {
		problems = append(problems, "plan.ab_test is only possible when e-mail is one of the channels")
	}

	return problems
}

func validateQuestions(r Result) []string {
	var problems []string
	if r.Plan != nil {
		problems = append(problems, `plan must be null when status is "needs_clarification"`)
	}
	if len(r.Questions) == 0 || len(r.Questions) > maxQuestions {
		problems = append(problems, fmt.Sprintf("ask between 1 and %d questions, not %d", maxQuestions, len(r.Questions)))
	}

	seen := map[string]bool{}
	for i, q := range r.Questions {
		if strings.TrimSpace(q.ID) == "" || strings.TrimSpace(q.Question) == "" {
			problems = append(problems, fmt.Sprintf("questions[%d] needs an id and a question", i))
		}
		if seen[q.ID] {
			problems = append(problems, fmt.Sprintf("question id %q is used twice", q.ID))
		}
		seen[q.ID] = true
	}

	return problems
}

func uniq[T comparable](items []T) []T {
	var out []T
	for _, item := range items {
		if !slices.Contains(out, item) {
			out = append(out, item)
		}
	}

	return out
}

func mustSchema(raw []byte) map[string]any {
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		panic(fmt.Sprintf("planning: invalid schema: %v", err))
	}

	return schema
}
