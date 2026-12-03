package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/planning"
	"app/services"
)

// LLMPlan runs the planning step on a brief and prints the result with the calls it
// made, to try prompts against the real model.
type LLMPlan struct{}

func (*LLMPlan) Name() string        { return "llm:plan" }
func (*LLMPlan) Description() string { return "Turn a campaign brief into a plan with Claude" }

func (*LLMPlan) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "BRIEF", Description: "The campaign request, in natural language", Required: true, Many: true}}
}

func (*LLMPlan) Run(ctx context.Context, c *console.Console) error {
	lastID, err := db.SelectOne[int64](ctx, "select coalesce(max(id), 0) from ai_generations")
	if err != nil {
		return err
	}

	c.Info("Asking Claude for a plan...")
	result, genErr := planning.Generate(ctx, services.From(ctx).LLM, planning.Input{
		Brief: strings.Join(c.Args, " "),
		Today: date.Now(ctx),
	})

	calls, err := model.Query[models.AIGeneration]().WhereGt("id", lastID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	rows := make([][]string, 0, len(calls))
	for _, call := range calls {
		rows = append(rows, []string{
			fmt.Sprint(call.Attempt), call.Model, string(call.Status),
			fmt.Sprintf("%d / %d / %d / %d", call.InputTokens, call.CacheWriteTokens, call.CacheReadTokens, call.OutputTokens),
			call.CostUSD.String(), fmt.Sprintf("%d ms", deref(call.LatencyMS)),
		})
	}
	c.Table([]string{"Attempt", "Model", "Status", "Tokens in / cache write / cache read / out", "Cost USD", "Latency"}, rows)

	if genErr != nil {
		return genErr
	}

	out, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	c.Line(string(out))

	return nil
}

func deref(v *int64) int64 {
	if v == nil {
		return 0
	}

	return *v
}
