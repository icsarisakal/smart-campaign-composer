package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

// Fake answers from a script instead of the network. Queue replies with Reply or
// Fail; each Complete takes the next one and records the request it was given.
type Fake struct {
	mu       sync.Mutex
	script   []fakeStep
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
	if len(f.script) == 0 {
		return Response{}, fmt.Errorf("llm fake: no reply queued for request %d", len(f.Requests))
	}
	step := f.script[0]
	f.script = f.script[1:]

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
