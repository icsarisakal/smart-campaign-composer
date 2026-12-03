package theme

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"app/llm"
	"app/models"
)

//go:embed prompt.v1.md
var promptV1 string

//go:embed schema.v1.json
var schemaV1 []byte

var (
	Prompt = llm.Prompt{Name: "theme", Version: "v1", System: promptV1}
	Schema = mustSchema(schemaV1)
)

// Edit is Claude's change to a theme.
type Edit struct {
	HTML    string `json:"html"`
	CSS     string `json:"css"`
	Summary string `json:"summary"`
}

// Chat asks Claude to change t as request says, and saves the result as a chat revision.
// The validator's problems drive the correction loop, so a saved edit always renders.
func Chat(ctx context.Context, service *llm.Service, t *models.BrandTheme, request string) (Edit, error) {
	edit, err := llm.Generate(ctx, service, llm.Task[Edit]{
		Step:   models.StepTheme,
		Prompt: Prompt,
		Schema: Schema,
		Messages: []llm.Message{llm.UserMessage(fmt.Sprintf(
			"Current theme HTML:\n```html\n%s\n```\n\nCurrent CSS:\n```css\n%s\n```\n\nChange request:\n%s",
			t.HTML, t.CSS, request,
		))},
		Effort:    llm.Medium,
		MaxTokens: 16_000,
		Validate:  func(e Edit) []string { return Validate(e.HTML, e.CSS) },
	})
	if err != nil {
		return Edit{}, err
	}

	if err := Save(ctx, t, edit.HTML, edit.CSS, models.FromChat, &request); err != nil {
		return Edit{}, err
	}

	return edit, nil
}

func mustSchema(raw []byte) map[string]any {
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		panic(fmt.Sprintf("theme: invalid schema: %v", err))
	}

	return schema
}
