package llm

import "go.laravel.com/numeric"

// price is USD per million tokens, in thousandths of a dollar so Haiku's cent
// fractions stay integers. Cache writes use the 5-minute TTL rate (1.25x input).
type price struct {
	input, output, cacheWrite, cacheRead int64
}

var prices = map[Model]price{
	Opus:   {input: 4_000, output: 20_000, cacheWrite: 5_000, cacheRead: 200},
	Sonnet: {input: 2_000, output: 10_000, cacheWrite: 2_500, cacheRead: 100},
	Haiku:  {input: 100, output: 500, cacheWrite: 125, cacheRead: 10},
}

// Haiku 5.5 bills a prompt above 100K tokens at five times the rate.
var haikuLongPrompt = price{input: 500, output: 2_500, cacheWrite: 625, cacheRead: 50}

const haikuLongPromptTokens = 100_000

// Cost is the USD cost of a call, to six decimal places. Unknown models cost zero.
func Cost(model Model, u Usage) numeric.Decimal {
	p, ok := prices[model]
	if !ok {
		return numeric.FromInt(0)
	}
	if model == Haiku && u.InputTokens+u.CacheReadTokens+u.CacheWriteTokens > haikuLongPromptTokens {
		p = haikuLongPrompt
	}

	milliDollarTokens := u.InputTokens*p.input + u.OutputTokens*p.output +
		u.CacheWriteTokens*p.cacheWrite + u.CacheReadTokens*p.cacheRead

	// tokens x (USD/1M tokens x 1000) / 10^9 = USD...
	return numeric.New(milliDollarTokens, 9).Round(6)
}
