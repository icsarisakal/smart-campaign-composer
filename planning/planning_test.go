package planning_test

import (
	"strings"
	"testing"

	"app/models"
	"app/planning"
)

func readyPlan(change func(*planning.Plan)) planning.Result {
	plan := planning.Plan{
		Name: "Sepet hatırlatma", Objective: "Sepetleri satışa çevirmek", Channels: []models.Channel{models.SMS},
		AudienceDescription: "Son 30 günde sepete ekleyip almayanlar", KeyMessage: "Sepetin seni bekliyor",
		Tone: "samimi", Language: "tr", Constraints: []string{},
	}
	if change != nil {
		change(&plan)
	}

	return planning.Result{Status: planning.Ready, Questions: []planning.Question{}, Plan: &plan}
}

func TestValidate(t *testing.T) {
	question := planning.Question{ID: "channel", Question: "Hangi kanal?", Reason: "Kanal belli değil"}

	cases := []struct {
		name   string
		result planning.Result
		want   string
	}{
		{"a complete plan", readyPlan(nil), ""},
		{"no channel", readyPlan(func(p *planning.Plan) { p.Channels = nil }), "at least one channel"},
		{"a repeated channel", readyPlan(func(p *planning.Plan) { p.Channels = []models.Channel{models.SMS, models.SMS} }), "must not repeat"},
		{"A/B on SMS only", readyPlan(func(p *planning.Plan) { p.ABTest = true }), "ab_test is only possible"},
		{"A/B with e-mail", readyPlan(func(p *planning.Plan) {
			p.ABTest = true
			p.Channels = []models.Channel{models.SMS, models.Email}
		}), ""},
		{"an empty key message", readyPlan(func(p *planning.Plan) { p.KeyMessage = " " }), "plan.key_message must not be empty"},
		{"ready without a plan", planning.Result{Status: planning.Ready}, "plan is required"},
		{"questions", planning.Result{Status: planning.NeedsClarification, Questions: []planning.Question{question}}, ""},
		{"no questions", planning.Result{Status: planning.NeedsClarification}, "between 1 and 3"},
		{"four questions", planning.Result{Status: planning.NeedsClarification, Questions: []planning.Question{
			question, {ID: "a", Question: "?"}, {ID: "b", Question: "?"}, {ID: "c", Question: "?"},
		}}, "between 1 and 3"},
		{"a repeated question id", planning.Result{Status: planning.NeedsClarification, Questions: []planning.Question{question, question}}, "used twice"},
		{"questions with a plan", planning.Result{Status: planning.NeedsClarification, Questions: []planning.Question{question}, Plan: readyPlan(nil).Plan}, "plan must be null"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			problems := strings.Join(planning.Validate(c.result), "; ")
			if c.want == "" && problems != "" {
				t.Errorf("problems = %q, want none", problems)
			}
			if c.want != "" && !strings.Contains(problems, c.want) {
				t.Errorf("problems = %q, want one mentioning %q", problems, c.want)
			}
		})
	}
}

func TestTheSchemaRequiresEveryPlanField(t *testing.T) {
	plan := planning.Schema["$defs"].(map[string]any)["plan"].(map[string]any)
	properties := plan["properties"].(map[string]any)
	required := plan["required"].([]any)

	if len(required) != len(properties) {
		t.Errorf("plan requires %d of %d fields; structured outputs need every field required", len(required), len(properties))
	}
}
