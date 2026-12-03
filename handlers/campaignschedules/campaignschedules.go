// Package campaignschedules approves and schedules a campaign, moves its send time,
// and reverts it to draft. The workflow makes each change; these handlers check what
// they can first, so the marketer gets an answer at once.
package campaignschedules

import (
	"strings"
	"time"
	_ "time/tzdata"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/campaigns"
	"app/models"
	"app/workflows"
)

// Marketers pick times in Turkey; campaigns store them in UTC.
var istanbul = mustLocation("Europe/Istanbul")

type Schedule struct {
	When        string  `json:"when"`
	ScheduledAt *string `json:"scheduled_at"`
}

func (f *Schedule) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.When, rule.Required, rule.In("now", "later")),
		rule.Field(&f.ScheduledAt, rule.When(f.When == "later", rule.Required)),
	)
}

func (f *Schedule) time() (time.Time, bool) {
	if f.When == "now" || f.ScheduledAt == nil {
		return time.Time{}, true
	}
	at, err := time.ParseInLocation("2006-01-02T15:04", *f.ScheduledAt, istanbul)

	return at.UTC(), err == nil
}

// Store approves the campaign and schedules it.
func Store(r *web.Request) *web.Response {
	c, form, ok, response := load(r)
	if !ok {
		return response
	}

	missing, err := campaigns.Readiness(r, c.ID)
	if err != nil {
		return web.Fail(err)
	}
	if len(missing) > 0 {
		return web.Invalid("schedule", strings.Join(missing, "\n"))
	}

	at, _ := form.time()

	return send(r, c, workflows.Command{Action: workflows.Approve, ScheduledAt: at}, "Kampanya onaylandı ve planlanıyor.")
}

// Update moves a scheduled campaign's send time.
func Update(r *web.Request) *web.Response {
	c, form, ok, response := load(r)
	if !ok {
		return response
	}
	if c.Status != models.Scheduled {
		return web.Invalid("schedule", "Yalnızca planlanmış bir kampanyanın zamanı değiştirilebilir.")
	}

	at, _ := form.time()

	return send(r, c, workflows.Command{Action: workflows.Reschedule, ScheduledAt: at}, "Gönderim zamanı güncelleniyor.")
}

// Destroy takes a scheduled campaign back to draft.
func Destroy(r *web.Request) *web.Response {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if c.SendingStartedAt != nil {
		message, _ := campaigns.Explain(campaigns.ErrSendingStarted)
		inertia.Flash(r, "error", message)
		return web.Back()
	}
	if c.Status != models.Scheduled {
		return web.Invalid("schedule", "Kampanya planlanmış değil.")
	}

	return send(r, c, workflows.Command{Action: workflows.Revert}, "Kampanya taslağa alınıyor; parçaları yeniden onaylamanız gerekecek.")
}

func load(r *web.Request) (models.Campaign, *Schedule, bool, *web.Response) {
	c, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return c, nil, false, web.Fail(err)
	}
	form, err := r.Validate[Schedule]()
	if err != nil {
		return c, nil, false, web.Fail(err)
	}
	at, ok := form.time()
	if !ok {
		return c, nil, false, web.Invalid("scheduled_at", "Tarih ve saat okunamadı.")
	}
	if !at.IsZero() && at.Before(time.Now().Add(-time.Minute)) {
		return c, nil, false, web.Invalid("scheduled_at", "Geçmiş bir zaman seçilemez.")
	}

	return c, &form, true, nil
}

func send(r *web.Request, c models.Campaign, command workflows.Command, notice string) *web.Response {
	resumed, err := workflow.Resume(r, workflows.CommandsFor(c.ID), command)
	if err != nil {
		return web.Fail(err)
	}
	if resumed == workflow.ResumeNotFound {
		inertia.Flash(r, "error", "Kampanyanın workflow'u komut beklemiyor.")
	} else {
		inertia.Flash(r, "toast", notice)
	}

	return web.RedirectRoute("campaigns.show", "campaign", c.ID)
}

func mustLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}

	return location
}
