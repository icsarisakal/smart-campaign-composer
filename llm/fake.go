package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

// Fake answers from a script instead of the network. Queue replies with Reply or
// Fail; each Complete takes the next one and records the request it was given.
type Fake struct {
	mu       sync.Mutex
	script   []fakeStep
	byPrompt map[string][]fakeStep
	Requests []Request
}

type fakeStep struct {
	output any
	err    error
	usage  Usage
}

func NewFake() *Fake {
	return &Fake{}
}

// Reply queues a reply whose output is v encoded as JSON.
func (f *Fake) Reply(v any) *Fake {
	return f.push(fakeStep{output: v, usage: Usage{InputTokens: 1000, OutputTokens: 500}})
}

// ReplyFor queues a reply for requests whose prompt is named name, such as
// "content.sms". Calls that run in parallel take their own replies whatever their order.
func (f *Fake) ReplyFor(name string, v any) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.byPrompt == nil {
		f.byPrompt = map[string][]fakeStep{}
	}
	f.byPrompt[name] = append(f.byPrompt[name], fakeStep{output: v, usage: Usage{InputTokens: 1000, OutputTokens: 500}})

	return f
}

// FailFor queues an error for requests whose prompt is named name.
func (f *Fake) FailFor(name string, err error) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.byPrompt == nil {
		f.byPrompt = map[string][]fakeStep{}
	}
	f.byPrompt[name] = append(f.byPrompt[name], fakeStep{err: err})

	return f
}

// Fail queues an error, such as a RateLimitError or RefusalError.
func (f *Fake) Fail(err error) *Fake {
	return f.push(fakeStep{err: err})
}

func (f *Fake) push(step fakeStep) *Fake {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.script = append(f.script, step)

	return f
}

func (f *Fake) Complete(_ context.Context, req Request) (Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Requests = append(f.Requests, req)
	name, _, _ := strings.Cut(req.Prompt, "@")
	var step fakeStep
	switch {
	case len(f.byPrompt[name]) > 0:
		step, f.byPrompt[name] = f.byPrompt[name][0], f.byPrompt[name][1:]
	case len(f.script) > 0:
		step, f.script = f.script[0], f.script[1:]
	default:
		return Response{}, fmt.Errorf("llm fake: no reply queued for %s (request %d)", req.Prompt, len(f.Requests))
	}

	if step.err != nil {
		return Response{Model: req.Model}, step.err
	}

	output, err := json.Marshal(step.output)
	if err != nil {
		return Response{}, err
	}
	turn, err := json.Marshal(map[string]any{
		"role":    "assistant",
		"model":   req.Model,
		"content": []map[string]any{{"type": "text", "text": string(output)}},
	})
	if err != nil {
		return Response{}, err
	}

	return Response{Model: req.Model, Output: output, Turn: turn, Usage: step.usage}, nil
}
