package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/llm"
)

type Services struct {
	LLM llm.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{LLM: newLLM(env)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// newLLM uses Claude when an API key is set, unless LLM_DRIVER=fake asks for the
// scripted fake that tests use. The fake has no replies queued, so it fails every call.
func newLLM(env *config.Env) llm.Client {
	key := env.String("ANTHROPIC_API_KEY", "")
	if env.String("LLM_DRIVER", "anthropic") == "fake" || key == "" {
		return llm.NewFake()
	}

	return llm.NewAnthropic(key, time.Duration(env.Int("LLM_TIMEOUT", 120))*time.Second)
}
