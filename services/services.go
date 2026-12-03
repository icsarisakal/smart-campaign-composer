package services

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/llm"
)

type Services struct {
	LLM *llm.Service
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{LLM: newLLM(env)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// newLLM uses Claude when an API key is set, unless LLM_DRIVER=fake asks for the
// scripted fake that tests use. The fake has no replies queued, so it fails every call.
// LLM_MODEL and LLM_FALLBACK_MODEL ("none" turns it off) set the defaults that apply
// until the settings panel saves a choice.
func newLLM(env *config.Env) *llm.Service {
	defaults := llm.DefaultSettings
	if m, ok := llm.ParseModel(env.String("LLM_MODEL", "")); ok {
		defaults.Model = m
	}
	switch fallback := env.String("LLM_FALLBACK_MODEL", ""); fallback {
	case "none":
		defaults.Fallback = ""
	default:
		if m, ok := llm.ParseModel(fallback); ok {
			defaults.Fallback = m
		}
	}
	if defaults.Fallback == defaults.Model {
		defaults.Fallback = ""
	}

	var client llm.Client = llm.NewFake()
	key := env.String("ANTHROPIC_API_KEY", "")
	if env.String("LLM_DRIVER", "anthropic") != "fake" && key != "" {
		client = llm.NewAnthropic(key, time.Duration(env.Int("LLM_TIMEOUT", 120))*time.Second)
	}

	return &llm.Service{Client: client, Defaults: defaults}
}
