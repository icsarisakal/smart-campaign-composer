// Package llm talks to Claude behind a small interface. Every call asks for JSON that
// matches a schema (structured outputs); Generate adds the business-rule checks, the
// correction retries, the client-side fallback model and the ai_generations record.
package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type Model string

const (
	Opus   Model = "claude-opus-5-5"
	Sonnet Model = "claude-sonnet-5-5"
	Haiku  Model = "claude-haiku-5-5"
)

// Models are the choices offered in the settings panel, most capable first.
var Models = []Model{Opus, Sonnet, Haiku}

func (m Model) Label() string {
	switch m {
	case Opus:
		return "Claude Opus 5.5"
	case Sonnet:
		return "Claude Sonnet 5.5"
	case Haiku:
		return "Claude Haiku 5.5"
	}

	return string(m)
}

type Effort string

const (
	Low    Effort = "low"
	Medium Effort = "medium"
	High   Effort = "high"
)

type Role string

const (
	User      Role = "user"
	Assistant Role = "assistant"
)

// Message is one turn. A user turn carries Text. An assistant turn carries Turn, the
// reply exactly as the provider returned it, thinking blocks included, because a
// correction request must send the earlier reply back unchanged.
type Message struct {
	Role Role
	Text string
	Turn json.RawMessage
}

func UserMessage(text string) Message {
	return Message{Role: User, Text: text}
}

type Request struct {
	// Prompt is the prompt's ID, such as "plan@v1", for logs and fakes.
	Prompt    string
	Model     Model
	System    string
	Messages  []Message
	Schema    map[string]any
	Effort    Effort
	MaxTokens int64
}

type Usage struct {
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
}

type Response struct {
	Model   Model
	Output  json.RawMessage
	Turn    json.RawMessage
	Usage   Usage
	Latency time.Duration
}

type Client interface {
	Complete(ctx context.Context, req Request) (Response, error)
}

// RateLimitError is a 429 that outlasted the SDK's own retries.
type RateLimitError struct {
	RetryAfter time.Duration
	Err        error
}

func (e *RateLimitError) Error() string { return "claude rate limited: " + e.Err.Error() }
func (e *RateLimitError) Unwrap() error { return e.Err }

// UnavailableError is an overload (529), a 5xx or a lost connection that outlasted the
// SDK's own retries.
type UnavailableError struct {
	Status     int
	RetryAfter time.Duration
	Err        error
}

func (e *UnavailableError) Error() string {
	return fmt.Sprintf("claude unavailable (status %d): %v", e.Status, e.Err)
}
func (e *UnavailableError) Unwrap() error { return e.Err }

// RefusalError is a reply that stopped with stop_reason "refusal".
type RefusalError struct {
	Category string
}

func (e *RefusalError) Error() string { return "claude refused the request: " + e.Category }

// ErrTruncated is a reply cut off by max_tokens; its JSON is incomplete.
var ErrTruncated = errors.New("claude reply hit max_tokens")

// InvalidOutputError is returned when every correction attempt still broke the rules.
type InvalidOutputError struct {
	Problems []string
}

func (e *InvalidOutputError) Error() string {
	return fmt.Sprintf("claude output still invalid after corrections: %v", e.Problems)
}

// RetryAfter reports whether err is temporary and how long to wait before trying again.
// Workflow steps use it to schedule their own retry.
func RetryAfter(err error) (time.Duration, bool) {
	var limited *RateLimitError
	if errors.As(err, &limited) {
		return limited.RetryAfter, true
	}

	var unavailable *UnavailableError
	if errors.As(err, &unavailable) {
		return unavailable.RetryAfter, true
	}

	return 0, false
}

// shouldFallBack reports whether another model may succeed where this one failed: a
// refusal, an outage, or a rate limit, which Anthropic counts per model.
func shouldFallBack(err error) bool {
	var refusal *RefusalError
	var unavailable *UnavailableError
	var limited *RateLimitError

	return errors.As(err, &refusal) || errors.As(err, &unavailable) || errors.As(err, &limited)
}
