package feature_test

import (
	"encoding/json"
	"net/url"
	"testing"

	"app/llm"
	"app/models"
	"app/segment"
	"app/services"
	"app/tests"
)

func TestTheSegmentLabShowsTheCatalogAndAnExample(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)

	client.Get("/segments/lab").
		AssertOK().
		AssertInertia("Segments/Lab").
		AssertProp("catalog.fields.2.field", "city").
		AssertProp("catalog.fields.2.enum_values", []string{"Ankara"}).
		AssertProp("model", llm.Opus.Label())
}

func TestTheSegmentLabPreviewsADefinition(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	def, _ := json.Marshal(segmentOf(segment.All, []segment.Condition{cityIn(`["Ankara"]`)}, nil))

	client.Post("/segments/lab/previews", url.Values{"definition": {string(def)}}).
		AssertRedirect("/").
		AssertFlash("preview.total_matched", 1).
		AssertFlash("preview.reachable_sms", 1)
}

func TestTheSegmentLabRejectsADefinitionOutsideTheCatalog(t *testing.T) {
	client := tests.SignedIn(t)

	client.Post("/segments/lab/previews", url.Values{"definition": {`{"version":1,"channels":["sms"],"match":"all",` +
		`"conditions":[{"field":"password","operator":"eq","value":"x"}],"events":[],"exclude":{"no_consent":true,"freq_cap_days":7}}`}}).
		AssertInvalid("definition")
	client.Post("/segments/lab/previews", url.Values{"definition": {`not json`}}).
		AssertInvalid("definition")
}

func TestTheSegmentLabDraftsADefinitionWithClaude(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	fake := services.From(client.Context()).LLM.Client.(*llm.Fake)
	fake.Reply(segmentOf(segment.All, []segment.Condition{cityIn(`["Ankara"]`)}, nil, models.SMS, models.Email))

	response := client.PostJSON("/segments/lab/drafts", map[string]any{
		"description": "Ankara'daki müşteriler",
		"channels":    []string{"sms", "email"},
	}).AssertRedirect("/")

	def, err := segment.Parse([]byte(response.Flash[string]("definition")))
	if err != nil {
		t.Fatal(err)
	}
	if len(def.Channels) != 2 || def.Conditions[0].Field != "city" {
		t.Errorf("drafted definition = %+v", def)
	}
	if fake.Requests[0].Effort != llm.Medium {
		t.Errorf("effort = %q, want medium", fake.Requests[0].Effort)
	}
}

func TestTheSegmentLabExplainsWhenClaudeIsUnavailable(t *testing.T) {
	client := tests.SignedIn(t)
	smsCustomer(client, "Ankara", false)
	if err := llm.SaveSettings(client.Context(), llm.Settings{Model: llm.Sonnet}); err != nil {
		t.Fatal(err)
	}
	services.From(client.Context()).LLM.Client.(*llm.Fake).Fail(&llm.UnavailableError{Status: 529})

	client.PostJSON("/segments/lab/drafts", map[string]any{"description": "Ankara", "channels": []string{"sms"}}).
		AssertInvalid("description")
}
