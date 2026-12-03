// Package campaignanswers takes the marketer's answers to Claude's questions about a
// brief and lets the workflow plan with them.
package campaignanswers

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/campaigns"
	"app/models"
	"app/planning"
	"app/workflows"
)

type Answer struct {
	QuestionID string `json:"question_id"`
	Question   string `json:"question"`
	Answer     string `json:"answer"`
}

func (a *Answer) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.QuestionID, rule.Required),
		rule.Field(&a.Answer, rule.Required, rule.Max(1000)),
	)
}

type StoreAnswers struct {
	Answers []Answer `json:"answers"`
}

func (f *StoreAnswers) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Answers, rule.Required, rule.Max(3)))
}

func Store(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreAnswers]()
	if err != nil {
		return web.Fail(err)
	}

	answers := make([]planning.Answer, 0, len(form.Answers))
	for _, a := range form.Answers {
		answers = append(answers, planning.Answer{QuestionID: a.QuestionID, Question: a.Question, Answer: a.Answer})
	}

	round, err := campaigns.SaveAnswers(r, c.ID, answers)
	if message, ok := campaigns.Explain(err); ok {
		inertia.Flash(r, "error", message)
		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}
	if _, err := workflow.Resume(r, workflows.AnswersFor(c.ID, round), true); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}
