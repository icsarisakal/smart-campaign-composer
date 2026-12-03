package feature_test

import (
	"net/url"
	"testing"

	"app/llm"
	"app/tests"
)

func TestTheAISettingsPageShowsTheDefaults(t *testing.T) {
	client := tests.SignedIn(t)

	client.Get("/settings/ai").
		AssertOK().
		AssertInertia("Settings/AI").
		AssertProp("settings.model", string(llm.Opus)).
		AssertProp("settings.fallback", string(llm.Sonnet)).
		AssertProp("models.2.value", string(llm.Haiku))
}

func TestTheAISettingsCanBeChanged(t *testing.T) {
	client := tests.SignedIn(t)

	client.Put("/settings/ai", url.Values{"model": {string(llm.Haiku)}, "fallback": {string(llm.Sonnet)}}).
		AssertRedirect("/settings/ai")

	assertSettings(t, client.Context(), llm.Settings{Model: llm.Haiku, Fallback: llm.Sonnet})
}

func TestTheAIFallbackCanBeTurnedOff(t *testing.T) {
	client := tests.SignedIn(t)

	client.Put("/settings/ai", url.Values{"model": {string(llm.Sonnet)}, "fallback": {""}}).
		AssertRedirect("/settings/ai")

	assertSettings(t, client.Context(), llm.Settings{Model: llm.Sonnet})
}

func TestTheAISettingsRejectAnUnknownModel(t *testing.T) {
	client := tests.SignedIn(t)

	client.Put("/settings/ai", url.Values{"model": {"gpt-5"}, "fallback": {"claude-opus-4-8"}}).
		AssertInvalid("model", "fallback")
}
