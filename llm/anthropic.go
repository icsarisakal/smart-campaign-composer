package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Anthropic calls the Claude Messages API through the official Go SDK. The SDK retries
// 408/409/429/5xx and lost connections twice, honouring retry-after; what still fails
// comes back as a RateLimitError or UnavailableError for the caller's own retry.
type Anthropic struct {
	client anthropic.Client
}

func NewAnthropic(apiKey string, timeout time.Duration, opts ...option.RequestOption) *Anthropic {
	opts = append([]option.RequestOption{
		option.WithAPIKey(apiKey),
		option.WithMaxRetries(2),
		option.WithRequestTimeout(timeout),
		// Spans come from our own tracing.Start around each call; the SDK would use
		// OpenTelemetry's global provider, which this app does not register...
		option.WithoutOpenTelemetry(),
	}, opts...)

	return &Anthropic{client: anthropic.NewClient(opts...)}
}

func (a *Anthropic) Complete(ctx context.Context, req Request) (Response, error) {
	params, err := messageParams(req)
	if err != nil {
		return Response{}, err
	}

	message, err := a.client.Messages.New(ctx, params)
	if err != nil {
		return Response{}, classify(err)
	}

	usage := Usage{
		InputTokens:      message.Usage.InputTokens,
		OutputTokens:     message.Usage.OutputTokens,
		CacheReadTokens:  message.Usage.CacheReadInputTokens,
		CacheWriteTokens: message.Usage.CacheCreationInputTokens,
	}
	response := Response{Model: Model(message.Model), Turn: json.RawMessage(message.RawJSON()), Usage: usage}

	switch message.StopReason {
	case anthropic.StopReasonRefusal:
		return response, &RefusalError{Category: string(message.StopDetails.Category)}
	case anthropic.StopReasonMaxTokens:
		return response, ErrTruncated
	}

	for _, block := range message.Content {
		if text, ok := block.AsAny().(anthropic.TextBlock); ok {
			response.Output = json.RawMessage(text.Text)
			return response, nil
		}
	}

	return response, errors.New("claude reply had no text block")
}

func messageParams(req Request) (anthropic.MessageNewParams, error) {
	messages := make([]anthropic.MessageParam, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role == User {
			messages = append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(m.Text)))
			continue
		}

		var reply anthropic.Message
		if err := json.Unmarshal(m.Turn, &reply); err != nil {
			return anthropic.MessageNewParams{}, fmt.Errorf("decode earlier reply: %w", err)
		}
		messages = append(messages, reply.ToParam())
	}

	return anthropic.MessageNewParams{
		Model:     anthropic.Model(req.Model),
		MaxTokens: req.MaxTokens,
		System: []anthropic.TextBlockParam{{
			Text:         req.System,
			CacheControl: anthropic.NewCacheControlEphemeralParam(),
		}},
		Messages: messages,
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffort(req.Effort),
			Format: anthropic.JSONOutputFormatParam{Schema: req.Schema},
		},
	}, nil
}

func classify(err error) error {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		if errors.Is(err, context.Canceled) {
			return err
		}
		return &UnavailableError{Err: err}
	}

	wait := retryAfter(apiErr.Response)
	switch {
	case apiErr.StatusCode == http.StatusTooManyRequests:
		return &RateLimitError{RetryAfter: wait, Err: err}
	case apiErr.StatusCode >= 500:
		return &UnavailableError{Status: apiErr.StatusCode, RetryAfter: wait, Err: err}
	}

	return err
}

func retryAfter(response *http.Response) time.Duration {
	if response == nil {
		return 0
	}

	value := response.Header.Get("Retry-After")
	if seconds, err := strconv.Atoi(value); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(time.Until(at), 0)
	}

	return 0
}
