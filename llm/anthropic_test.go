package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"app/llm"
)

const reply = `{
	"id": "msg_1", "type": "message", "role": "assistant", "model": "claude-opus-5-5",
	"content": [
		{"type": "thinking", "thinking": "", "signature": "sig-1"},
		{"type": "text", "text": "{\"answer\":\"ok\"}"}
	],
	"stop_reason": "end_turn", "stop_sequence": null,
	"usage": {"input_tokens": 12, "output_tokens": 34, "cache_read_input_tokens": 1500, "cache_creation_input_tokens": 0}
}`

// server answers every request with status and body, and keeps the request bodies.
func server(t *testing.T, status int, body string, headers map[string]string) (*llm.Anthropic, *[]map[string]any) {
	t.Helper()
	var requests []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var decoded map[string]any
		_ = json.Unmarshal(raw, &decoded)
		requests = append(requests, decoded)

		for k, v := range headers {
			w.Header().Set(k, v)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	return llm.NewAnthropic("test-key", 5*time.Second, option.WithBaseURL(srv.URL), option.WithMaxRetries(0)), &requests
}

func request() llm.Request {
	return llm.Request{
		Model:     llm.Opus,
		System:    "You plan campaigns.",
		Messages:  []llm.Message{llm.UserMessage("Plan this.")},
		Schema:    map[string]any{"type": "object", "additionalProperties": false},
		Effort:    llm.Medium,
		MaxTokens: 16_000,
	}
}

func TestAnthropicSendsStructuredOutputEffortAndCachedSystemPrompt(t *testing.T) {
	client, requests := server(t, http.StatusOK, reply, nil)

	response, err := client.Complete(context.Background(), request())
	if err != nil {
		t.Fatal(err)
	}

	body := (*requests)[0]
	config := body["output_config"].(map[string]any)
	format := config["format"].(map[string]any)
	system := body["system"].([]any)[0].(map[string]any)
	if body["model"] != "claude-opus-5-5" || body["max_tokens"] != float64(16_000) {
		t.Errorf("model / max_tokens = %v / %v", body["model"], body["max_tokens"])
	}
	if config["effort"] != "medium" || format["type"] != "json_schema" || format["schema"] == nil {
		t.Errorf("output_config = %v, want medium effort and a json_schema format", config)
	}
	if system["cache_control"].(map[string]any)["type"] != "ephemeral" {
		t.Errorf("system = %v, want an ephemeral cache_control", system)
	}

	if string(response.Output) != `{"answer":"ok"}` {
		t.Errorf("output = %s", response.Output)
	}
	if response.Usage != (llm.Usage{InputTokens: 12, OutputTokens: 34, CacheReadTokens: 1500}) {
		t.Errorf("usage = %+v", response.Usage)
	}
}

func TestAnthropicSendsAnEarlierReplyBackWithItsThinkingBlocks(t *testing.T) {
	client, requests := server(t, http.StatusOK, reply, nil)
	first, err := client.Complete(context.Background(), request())
	if err != nil {
		t.Fatal(err)
	}

	followUp := request()
	followUp.Messages = append(followUp.Messages,
		llm.Message{Role: llm.Assistant, Turn: first.Turn},
		llm.UserMessage("Fix it."),
	)
	if _, err := client.Complete(context.Background(), followUp); err != nil {
		t.Fatal(err)
	}

	messages := (*requests)[1]["messages"].([]any)
	assistant := messages[1].(map[string]any)
	thinking := assistant["content"].([]any)[0].(map[string]any)
	if assistant["role"] != "assistant" || thinking["type"] != "thinking" || thinking["signature"] != "sig-1" {
		t.Errorf("assistant turn = %v, want the thinking block with its signature", assistant)
	}
}

func TestAnthropicReportsRateLimitsWithTheirRetryAfter(t *testing.T) {
	client, _ := server(t, http.StatusTooManyRequests,
		`{"type":"error","error":{"type":"rate_limit_error","message":"slow down"}}`,
		map[string]string{"Retry-After": "7"})

	_, err := client.Complete(context.Background(), request())

	var limited *llm.RateLimitError
	if !errors.As(err, &limited) || limited.RetryAfter != 7*time.Second {
		t.Errorf("err = %v, want a RateLimitError with 7s", err)
	}
}

func TestAnthropicReportsOverloadAsUnavailable(t *testing.T) {
	client, _ := server(t, 529, `{"type":"error","error":{"type":"overloaded_error","message":"busy"}}`, nil)

	_, err := client.Complete(context.Background(), request())

	if _, ok := llm.RetryAfter(err); !ok {
		t.Errorf("err = %v, want a retryable UnavailableError", err)
	}
}

func TestAnthropicReportsARefusal(t *testing.T) {
	refused := strings.Replace(reply, `"stop_reason": "end_turn"`, `"stop_reason": "refusal", "stop_details": {"type": "refusal", "category": "cyber", "explanation": "no"}`, 1)
	client, _ := server(t, http.StatusOK, refused, nil)

	_, err := client.Complete(context.Background(), request())

	var refusal *llm.RefusalError
	if !errors.As(err, &refusal) || refusal.Category != "cyber" {
		t.Errorf("err = %v, want a cyber RefusalError", err)
	}
}
