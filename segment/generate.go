package segment

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"app/llm"
	"app/models"
)

//go:embed prompt.v1.md
var promptV1 string

//go:embed schema.v1.json
var schemaV1 []byte

var Schema = mustSchema(schemaV1)

type GenerateInput struct {
	AudienceDescription string
	Channels            []models.Channel
	CampaignID          *int64
	// Previous and Feedback turn the call into a regeneration of an earlier definition.
	Previous *Definition
	Feedback string
}

// Generate asks Claude for a definition of the described audience. The catalog goes
// in the system prompt, which stays the same between calls and is cached; the
// validator's problems drive the correction loop.
func Generate(ctx context.Context, service *llm.Service, catalog Catalog, input GenerateInput) (Definition, error) {
	prompt, err := Prompt(catalog)
	if err != nil {
		return Definition{}, err
	}

	return llm.Generate(ctx, service, llm.Task[Definition]{
		Step:       models.StepSegment,
		Prompt:     prompt,
		Schema:     Schema,
		Messages:   []llm.Message{llm.UserMessage(request(input))},
		Effort:     llm.Medium,
		MaxTokens:  16_000,
		CampaignID: input.CampaignID,
		Validate: func(def Definition) []string {
			problems := Validate(def, catalog)
			if !sameChannels(def.Channels, input.Channels) {
				problems = append(problems, fmt.Sprintf("channels must be exactly %v", input.Channels))
			}
			return problems
		},
	})
}

// Prompt is the versioned system prompt with the catalog appended.
func Prompt(catalog Catalog) (llm.Prompt, error) {
	encoded, err := json.MarshalIndent(catalog, "", "  ")
	if err != nil {
		return llm.Prompt{}, err
	}

	return llm.Prompt{Name: "segment", Version: "v1", System: promptV1 + string(encoded)}, nil
}

func request(input GenerateInput) string {
	channels := make([]string, 0, len(input.Channels))
	for _, ch := range input.Channels {
		channels = append(channels, string(ch))
	}

	text := fmt.Sprintf("Channels: %s\n\nAudience:\n%s", strings.Join(channels, ", "), input.AudienceDescription)
	if input.Previous != nil {
		return text + llm.Revision(input.Previous, input.Feedback)
	}

	return text + llm.Revision(nil, input.Feedback)
}

func sameChannels(a, b []models.Channel) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(ch models.Channel) bool { return !slices.Contains(b, ch) })
}

func mustSchema(raw []byte) map[string]any {
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		panic(fmt.Sprintf("segment: invalid schema: %v", err))
	}

	return schema
}
