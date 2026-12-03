package feature_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/llm"
	"app/models"
	"app/tests"
)

type answer struct {
	Answer string `json:"answer"`
}

func service(client llm.Client) *llm.Service {
	return &llm.Service{Client: client, Defaults: llm.DefaultSettings}
}

func answerTask() llm.Task[answer] {
	return llm.Task[answer]{
		Step:      models.StepPlan,
		Prompt:    llm.Prompt{Name: "test", Version: "v1", System: "Answer."},
		Schema:    map[string]any{"type": "object"},
		Messages:  []llm.Message{llm.UserMessage("Say ok.")},
		Effort:    llm.Low,
		MaxTokens: 1_000,
		Validate: func(a answer) []string {
			if a.Answer != "ok" {
				return []string{`answer must be "ok"`}
			}
			return nil
		},
	}
}

func TestGenerateReturnsAValidOutputAndRecordsTheCall(t *testing.T) {
	client := tests.SignedIn(t)
	fake := llm.NewFake().Reply(answer{Answer: "ok"})

	out, err := llm.Generate(client.Context(), service(fake), answerTask())
	if err != nil {
		t.Fatal(err)
	}

	if out.Answer != "ok" {
		t.Errorf("answer = %q, want ok", out.Answer)
	}
	if fake.Requests[0].Model != llm.Opus || fake.Requests[0].Effort != llm.Low {
		t.Errorf("request = %+v, want the default model at low effort", fake.Requests[0])
	}
	client.AssertDatabaseHas("ai_generations", db.Values{
		"step": "plan", "attempt": 1, "prompt_version": "test@v1", "model": string(llm.Opus),
		"status": "succeeded", "input_tokens": 1000, "output_tokens": 500, "cost_usd": "0.014000",
	})
}

func TestGenerateSendsTheProblemsBackAndAcceptsTheCorrection(t *testing.T) {
	client := tests.SignedIn(t)
	fake := llm.NewFake().Reply(answer{Answer: "nope"}).Reply(answer{Answer: "ok"})

	if _, err := llm.Generate(client.Context(), service(fake), answerTask()); err != nil {
		t.Fatal(err)
	}

	retry := fake.Requests[1].Messages
	if len(retry) != 3 || retry[1].Role != llm.Assistant || !strings.Contains(retry[2].Text, `answer must be "ok"`) {
		t.Errorf("correction request messages = %+v, want the reply and the problems", retry)
	}
	client.AssertDatabaseHas("ai_generations", db.Values{"attempt": 1, "status": "invalid"})
	client.AssertDatabaseHas("ai_generations", db.Values{"attempt": 2, "status": "succeeded"})
}

func TestGenerateGivesUpAfterTheLastCorrection(t *testing.T) {
	client := tests.SignedIn(t)
	fake := llm.NewFake().Reply(answer{Answer: "a"}).Reply(answer{Answer: "b"}).Reply(answer{Answer: "c"})

	_, err := llm.Generate(client.Context(), service(fake), answerTask())

	var invalid *llm.InvalidOutputError
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v, want InvalidOutputError", err)
	}
	client.AssertDatabaseCount("ai_generations", llm.MaxAttempts)
}

func TestGenerateFallsBackToTheFallbackModelOnARefusal(t *testing.T) {
	client := tests.SignedIn(t)
	fake := llm.NewFake().Fail(&llm.RefusalError{Category: "cyber"}).Reply(answer{Answer: "nope"}).Reply(answer{Answer: "ok"})

	if _, err := llm.Generate(client.Context(), service(fake), answerTask()); err != nil {
		t.Fatal(err)
	}

	used := []llm.Model{fake.Requests[0].Model, fake.Requests[1].Model, fake.Requests[2].Model}
	if used[0] != llm.Opus || used[1] != llm.Sonnet || used[2] != llm.Sonnet {
		t.Errorf("models = %v, want opus, then sonnet for every later call", used)
	}
	client.AssertDatabaseHas("ai_generations", db.Values{"attempt": 1, "model": string(llm.Opus), "status": "failed"})
	client.AssertDatabaseHas("ai_generations", db.Values{"attempt": 1, "model": string(llm.Sonnet), "status": "invalid"})
	client.AssertDatabaseHas("ai_generations", db.Values{"attempt": 2, "model": string(llm.Sonnet), "status": "succeeded"})
}

func TestGenerateReturnsTheErrorWhenTheFallbackIsOff(t *testing.T) {
	client := tests.SignedIn(t)
	if err := llm.SaveSettings(client.Context(), llm.Settings{Model: llm.Haiku}); err != nil {
		t.Fatal(err)
	}
	fake := llm.NewFake().Fail(&llm.RateLimitError{RetryAfter: 7 * time.Second, Err: errors.New("429")})

	_, err := llm.Generate(client.Context(), service(fake), answerTask())

	if wait, ok := llm.RetryAfter(err); !ok || wait != 7*time.Second {
		t.Errorf("RetryAfter(%v) = %s, %v; want 7s, true", err, wait, ok)
	}
	if len(fake.Requests) != 1 || fake.Requests[0].Model != llm.Haiku {
		t.Errorf("requests = %d (%v), want one to haiku", len(fake.Requests), fake.Requests)
	}
	client.AssertDatabaseHas("ai_generations", db.Values{"model": string(llm.Haiku), "status": "failed"})
}

func TestSaveSettingsTurnsOffAFallbackThatMatchesTheModel(t *testing.T) {
	client := tests.SignedIn(t)
	ctx := client.Context()

	if err := llm.SaveSettings(ctx, llm.Settings{Model: llm.Sonnet, Fallback: llm.Sonnet}); err != nil {
		t.Fatal(err)
	}

	assertSettings(t, ctx, llm.Settings{Model: llm.Sonnet})
}

func assertSettings(t *testing.T, ctx context.Context, want llm.Settings) {
	t.Helper()
	got, err := llm.LoadSettings(ctx, llm.DefaultSettings)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("settings = %+v, want %+v", got, want)
	}

	if _, err := model.Find[models.Setting](ctx, "llm"); err != nil {
		t.Errorf("settings row: %v", err)
	}
}
