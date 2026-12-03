package llm_test

import (
	"testing"

	"app/llm"
)

func TestCost(t *testing.T) {
	cases := []struct {
		name  string
		model llm.Model
		usage llm.Usage
		want  string
	}{
		{"opus with a cache write", llm.Opus, llm.Usage{InputTokens: 101, CacheWriteTokens: 1765, OutputTokens: 884}, "0.026909"},
		{"opus with a cache read", llm.Opus, llm.Usage{InputTokens: 43, CacheReadTokens: 1765, OutputTokens: 461}, "0.009745"},
		{"sonnet", llm.Sonnet, llm.Usage{InputTokens: 1_000_000, OutputTokens: 1_000_000}, "12.000000"},
		{"haiku short prompt", llm.Haiku, llm.Usage{InputTokens: 10_000, CacheReadTokens: 50_000, OutputTokens: 2_000}, "0.002500"},
		{"haiku long prompt", llm.Haiku, llm.Usage{InputTokens: 120_000, OutputTokens: 2_000}, "0.065000"},
		{"unknown model", llm.Model("other"), llm.Usage{InputTokens: 1_000}, "0"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := llm.Cost(c.model, c.usage).String(); got != c.want {
				t.Errorf("Cost = %s, want %s", got, c.want)
			}
		})
	}
}
