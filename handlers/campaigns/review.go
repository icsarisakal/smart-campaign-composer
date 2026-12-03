package campaigns

import (
	"encoding/json"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/analytics"
	"app/brand"
	"app/campaigns"
	"app/content"
	"app/insights"
	"app/models"
	"app/planning"
	"app/segment"
	"app/sms"
)

type campaignView struct {
	ID              int64                 `json:"id"`
	Name            string                `json:"name"`
	Brief           string                `json:"brief"`
	Status          models.CampaignStatus `json:"status"`
	Stage           models.Stage          `json:"stage"`
	ScheduledAt     *time.Time            `json:"scheduled_at"`
	SendingStarted  bool                  `json:"sending_started"`
	LastError       *string               `json:"last_error"`
	PlanApproval    models.Approval       `json:"plan_approval"`
	PlanVersion     int64                 `json:"plan_version"`
	SegmentApproval models.Approval       `json:"segment_approval"`
	SegmentStale    bool                  `json:"segment_stale"`
	CanRetry        bool                  `json:"can_retry"`
}

type segmentView struct {
	Definition string           `json:"definition"`
	Preview    *segment.Preview `json:"preview"`
}

type contentView struct {
	ID       int64                `json:"id"`
	Part     campaigns.Part       `json:"part"`
	Approval models.Approval      `json:"approval"`
	Stale    bool                 `json:"stale"`
	Version  int64                `json:"version"`
	SMS      *content.SMS         `json:"sms,omitempty"`
	Email    *content.EmailBlocks `json:"email,omitempty"`
	HTML     *string              `json:"html,omitempty"`
}

type callView struct {
	ID            int64                   `json:"id"`
	Step          models.GenerationStep   `json:"step"`
	PromptVersion string                  `json:"prompt_version"`
	Model         string                  `json:"model"`
	Attempt       int64                   `json:"attempt"`
	Status        models.GenerationStatus `json:"status"`
	CostUSD       string                  `json:"cost_usd"`
	LatencyMS     *int64                  `json:"latency_ms"`
	CreatedAt     time.Time               `json:"created_at"`
}

// review builds the review screen's props. It reads everything fresh, because the
// page polls while Claude writes.
func review(r *web.Request, c models.Campaign) (inertia.Props, error) {
	plan, hasPlan := campaigns.PlanOf(c)
	var planProp *planning.Plan
	var parts []campaigns.Part
	if hasPlan {
		planProp = &plan
		parts = campaigns.ContentParts(plan)
	}

	segmentProp, audience, err := segmentOf(r, c)
	if err != nil {
		return nil, err
	}
	contents, err := contentsOf(r, c, audience)
	if err != nil {
		return nil, err
	}
	missing, err := campaigns.Readiness(r, c.ID)
	if err != nil {
		return nil, err
	}
	calls, err := callsOf(r, c)
	if err != nil {
		return nil, err
	}
	delivery, err := deliveryOf(r, c)
	if err != nil {
		return nil, err
	}
	results, err := resultsOf(r, c)
	if err != nil {
		return nil, err
	}
	timeline, err := model.Query[models.ActivityLog]().WhereEq("campaign_id", c.ID).
		OrderByDesc("created_at").OrderByDesc("id").Limit(100).Get(r)
	if err != nil {
		return nil, err
	}

	var open *campaigns.Round
	if rounds := campaigns.RoundsOf(c); c.Stage == models.StageClarifying && len(rounds) > 0 {
		open = &rounds[len(rounds)-1]
	}

	return inertia.Props{
		"campaign": campaignView{
			ID: c.ID, Name: c.Name, Brief: c.Brief, Status: c.Status, Stage: c.Stage, ScheduledAt: c.ScheduledAt,
			SendingStarted: c.SendingStartedAt != nil, LastError: c.LastError,
			PlanApproval: c.PlanApproval, PlanVersion: c.PlanVersion,
			SegmentApproval: c.SegmentApproval, SegmentStale: c.SegmentStale,
			CanRetry: c.Stage == models.StageFailed && c.WorkflowRunID != nil,
		},
		"plan":      planProp,
		"questions": open,
		"segment":   segmentProp,
		"parts":     parts,
		"contents":  contents,
		"missing":   missing,
		"calls":     calls,
		"delivery":  delivery,
		"results":   results,
		"timeline":  timeline,
		"polling":   c.Stage == models.StageGenerating || c.Stage == models.StageSending || c.Stage == models.StageSummarizing,
	}, nil
}

func segmentOf(r *web.Request, c models.Campaign) (*segmentView, sms.Audience, error) {
	if c.SegmentID == nil {
		return nil, sms.Audience{}, nil
	}
	s, err := model.Find[models.Segment](r, *c.SegmentID)
	if err != nil {
		return nil, sms.Audience{}, err
	}
	encoded, err := json.MarshalIndent(s.Definition.V, "", "  ")
	if err != nil {
		return nil, sms.Audience{}, err
	}
	view := &segmentView{Definition: string(encoded)}

	def, err := segment.Parse(encoded)
	if err != nil {
		return view, sms.Audience{}, nil
	}
	catalog, err := segment.Load(r)
	if err != nil {
		return nil, sms.Audience{}, err
	}
	if problems := segment.Validate(def, catalog); len(problems) > 0 {
		return view, sms.Audience{}, nil
	}
	preview, err := segment.Run(r, catalog, def)
	if err != nil {
		return nil, sms.Audience{}, err
	}
	view.Preview = &preview
	names, err := segment.FirstNames(r, catalog, def, models.SMS)

	return view, sms.AudienceOf(names), err
}

func contentsOf(r *web.Request, c models.Campaign, audience sms.Audience) ([]contentView, error) {
	stored, err := model.Query[models.CampaignContent]().WhereEq("campaign_id", c.ID).OrderBy("channel").OrderBy("variant").Get(r)
	if err != nil {
		return nil, err
	}
	b, err := brand.Load(r)
	if err != nil {
		return nil, err
	}

	views := make([]contentView, 0, len(stored))
	for _, s := range stored {
		view := contentView{ID: s.ID, Part: campaigns.PartOf(s), Approval: s.Approval, Stale: s.Stale, Version: s.Version}
		if s.Channel == models.SMS && s.BodyText != nil {
			view.SMS = new(content.MeasureSMS(*s.BodyText, b.SMSOptOut, audience))
		}
		if s.Channel == models.Email {
			if blocks, err := content.BlocksOf(s); err == nil {
				view.Email = &blocks
			}
			view.HTML = s.BodyHTML
		}
		views = append(views, view)
	}

	return views, nil
}

func callsOf(r *web.Request, c models.Campaign) ([]callView, error) {
	generations, err := model.Query[models.AIGeneration]().WhereEq("campaign_id", c.ID).OrderByDesc("id").Limit(50).Get(r)
	if err != nil {
		return nil, err
	}

	calls := make([]callView, 0, len(generations))
	for _, g := range generations {
		calls = append(calls, callView{g.ID, g.Step, g.PromptVersion, g.Model, g.Attempt, g.Status, g.CostUSD.String(), g.LatencyMS, g.CreatedAt})
	}

	return calls, nil
}

// channelDelivery counts one channel's messages by status, and the messages that
// reached each engagement event. Sent includes the delivered ones.
type channelDelivery struct {
	Channel      models.Channel `json:"channel"`
	Total        int64          `json:"total"`
	Queued       int64          `json:"queued"`
	Sent         int64          `json:"sent"`
	Delivered    int64          `json:"delivered"`
	Failed       int64          `json:"failed"`
	Skipped      int64          `json:"skipped"`
	Opened       int64          `json:"opened"`
	Clicked      int64          `json:"clicked"`
	Converted    int64          `json:"converted"`
	Unsubscribed int64          `json:"unsubscribed"`
}

// deliveryOf counts the campaign's messages once sending has started.
func deliveryOf(r *web.Request, c models.Campaign) ([]channelDelivery, error) {
	if c.SendingStartedAt == nil {
		return nil, nil
	}

	return db.Select[channelDelivery](r, `select m.channel,
			count(*) as total,
			count(*) filter (where m.status = 'queued') as queued,
			count(*) filter (where m.status in ('sent', 'delivered')) as sent,
			count(*) filter (where m.status = 'delivered') as delivered,
			count(*) filter (where m.status = 'failed') as failed,
			count(*) filter (where m.status = 'skipped') as skipped,
			count(*) filter (where e.opened) as opened,
			count(*) filter (where e.clicked) as clicked,
			count(*) filter (where e.converted) as converted,
			count(*) filter (where e.unsubscribed) as unsubscribed
		from messages m
		left join lateral (
			select
				bool_or(me.type = 'opened') as opened,
				bool_or(me.type = 'clicked') as clicked,
				bool_or(me.type = 'converted') as converted,
				bool_or(me.type = 'unsubscribed') as unsubscribed
			from message_events me where me.message_id = m.id
		) e on true
		where m.campaign_id = ?
		group by m.channel
		order by m.channel desc`, c.ID)
}

type insightView struct {
	ID              int64                   `json:"id"`
	Summary         string                  `json:"summary"`
	Highlights      []string                `json:"highlights"`
	Recommendations []models.Recommendation `json:"recommendations"`
	Source          models.InsightSource    `json:"source"`
	CreatedAt       time.Time               `json:"created_at"`
}

type resultsView struct {
	Report       analytics.Report   `json:"report"`
	Timeline     analytics.Timeline `json:"timeline"`
	Insights     []insightView      `json:"insights"`
	WindowEndsAt time.Time          `json:"window_ends_at"`
}

// resultsOf reports a sent campaign's results and its summaries, newest first.
func resultsOf(r *web.Request, c models.Campaign) (*resultsView, error) {
	if c.Status != models.Sent || c.SendingStartedAt == nil {
		return nil, nil
	}

	report, err := analytics.CampaignReport(r, c.ID)
	if err != nil {
		return nil, err
	}
	timeline, err := analytics.CampaignTimeline(r, c.ID, *c.SendingStartedAt)
	if err != nil {
		return nil, err
	}
	stored, err := model.Query[models.CampaignInsight]().WhereEq("campaign_id", c.ID).OrderByDesc("id").Limit(10).Get(r)
	if err != nil {
		return nil, err
	}

	views := make([]insightView, 0, len(stored))
	for _, i := range stored {
		views = append(views, insightView{i.ID, i.Summary, i.Highlights.V, i.Recommendations.V, i.Source, i.CreatedAt})
	}

	return &resultsView{
		Report: report, Timeline: timeline, Insights: views,
		WindowEndsAt: c.SendingStartedAt.Add(insights.Window(r)),
	}, nil
}
