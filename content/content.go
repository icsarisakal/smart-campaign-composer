// Package content writes a campaign's SMS and e-mail with Claude, checks them against
// the channel rules, renders e-mails into the brand theme and stores the result.
package content

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"app/brand"
	"app/llm"
	"app/models"
	"app/planning"
	"app/sms"
)

// MaxSMSParts is the most parts a campaign SMS may take, opt-out text included.
const MaxSMSParts = 2

var (
	//go:embed sms.v1.md
	smsPromptV1 string
	//go:embed sms.v1.json
	smsSchemaV1 []byte
	//go:embed email.v1.md
	emailPromptV1 string
	//go:embed email.v1.json
	emailSchemaV1 []byte

	SMSPrompt   = llm.Prompt{Name: "content.sms", Version: "v1", System: smsPromptV1}
	SMSSchema   = mustSchema(smsSchemaV1)
	EmailPrompt = llm.Prompt{Name: "content.email", Version: "v1", System: emailPromptV1}
	EmailSchema = mustSchema(emailSchemaV1)
)

// Input is what every channel's content is written from.
type Input struct {
	Plan       planning.Plan
	Brand      brand.Settings
	CampaignID *int64
	// Feedback asks a regeneration to change the previous version.
	Feedback string
}

type SMSInput struct {
	Input
	// Audience sizes the worst case: the longest first name, and whether any name is
	// outside GSM-7.
	Audience sms.Audience
	// Previous is the body being regenerated, if any.
	Previous string
}

// SMS is a generated message. Body is what the marketer sees and edits; Message is
// what is sent, with the opt-out text; Info is its worst-case size.
type SMS struct {
	Body    string   `json:"body_text"`
	Message string   `json:"message"`
	Info    sms.Info `json:"info"`
}

func GenerateSMS(ctx context.Context, service *llm.Service, in SMSInput) (SMS, error) {
	type draft struct {
		BodyText string `json:"body_text"`
	}

	optOut := in.Brand.SMSOptOut
	out, err := llm.Generate(ctx, service, llm.Task[draft]{
		Step:   models.StepContent,
		Prompt: SMSPrompt,
		Schema: SMSSchema,
		Messages: []llm.Message{llm.UserMessage(request(in.Input,
			fmt.Sprintf("Opt-out text appended after your message (%s): %q", sms.Measure(" "+optOut).Describe(), optOut)) +
			revision(in.Previous != "", map[string]string{"body_text": in.Previous}, in.Feedback))},
		Effort:     llm.Medium,
		MaxTokens:  8_000,
		CampaignID: in.CampaignID,
		Validate:   func(d draft) []string { return CheckSMS(d.BodyText, optOut, in.Audience) },
	})
	if err != nil {
		return SMS{}, err
	}

	return MeasureSMS(out.BodyText, optOut, in.Audience), nil
}

// MeasureSMS composes body with the opt-out text and measures the worst case.
func MeasureSMS(body, optOut string, audience sms.Audience) SMS {
	message := sms.Compose(body, optOut)

	return SMS{Body: strings.TrimSpace(body), Message: message, Info: sms.WorstCase(message, audience)}
}

// CheckSMS returns the rule problems of an SMS body. It is used for Claude's output and
// for a marketer's edits alike.
func CheckSMS(body, optOut string, audience sms.Audience) []string {
	var problems []string
	if strings.TrimSpace(body) == "" {
		return []string{"body_text must not be empty"}
	}
	if unknown := sms.UnknownPlaceholders(body); len(unknown) > 0 {
		problems = append(problems, fmt.Sprintf("only %s may be used as a placeholder, not %v", sms.Placeholder, unknown))
	}
	if strings.Count(body, sms.Placeholder) > 1 {
		problems = append(problems, fmt.Sprintf("use %s at most once", sms.Placeholder))
	}
	if strings.Contains(body, optOut) || strings.Contains(strings.ToUpper(body), "RET YAZ") {
		problems = append(problems, "do not write the opt-out instruction; it is appended automatically")
	}

	info := MeasureSMS(body, optOut, audience).Info
	if info.Parts > MaxSMSParts {
		name := ""
		if strings.Contains(body, sms.Placeholder) {
			name = fmt.Sprintf(" and the longest first name %q", audience.LongestName)
		}
		problems = append(problems, fmt.Sprintf(
			"with the opt-out text appended%s the message is %s; it must fit in %d parts: at most 306 characters in GSM-7, 134 when any character needs UCS-2",
			name, info.Describe(), MaxSMSParts))
	}

	return problems
}

// EmailBlocks are the content Claude writes for an e-mail; the theme lays them out.
type EmailBlocks struct {
	Subject    string   `json:"subject"`
	Preheader  string   `json:"preheader"`
	Headline   string   `json:"headline"`
	Paragraphs []string `json:"paragraphs"`
	CTA        CTA      `json:"cta"`
}

type CTA struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type EmailInput struct {
	Input
	Variant models.Variant
	// AvoidSubject, when set, is the other variant's subject; this one must differ.
	AvoidSubject string
	// Previous is the variant being regenerated, if any.
	Previous *EmailBlocks
}

var angles = map[models.Variant]string{
	models.VariantA: "Variant A: lead with the benefit and the offer.",
	models.VariantB: "Variant B: lead with urgency or curiosity, with a subject line and opening clearly different from a benefit-led one.",
}

func GenerateEmail(ctx context.Context, service *llm.Service, in EmailInput) (EmailBlocks, error) {
	variant := in.Variant
	if variant == "" {
		variant = models.VariantA
	}
	angle := "Single e-mail, no A/B test."
	if in.Plan.ABTest {
		angle = angles[variant]
	}

	return llm.Generate(ctx, service, llm.Task[EmailBlocks]{
		Step:   models.StepContent,
		Prompt: EmailPrompt,
		Schema: EmailSchema,
		Messages: []llm.Message{llm.UserMessage(request(in.Input,
			fmt.Sprintf("Brand site for the call-to-action URL: %s\n%s", in.Brand.SiteURL, angle)) +
			revision(in.Previous != nil, in.Previous, in.Feedback))},
		Effort:     llm.Medium,
		MaxTokens:  8_000,
		CampaignID: in.CampaignID,
		Validate: func(b EmailBlocks) []string {
			problems := CheckEmail(b, in.Brand)
			if in.AvoidSubject != "" && strings.EqualFold(strings.TrimSpace(b.Subject), strings.TrimSpace(in.AvoidSubject)) {
				problems = append(problems, "the subject must differ from the other variant's subject: "+in.AvoidSubject)
			}
			return problems
		},
	})
}

// CheckEmail returns the rule problems of e-mail blocks.
func CheckEmail(b EmailBlocks, br brand.Settings) []string {
	var problems []string
	check := func(name, value string, limit int) {
		switch {
		case strings.TrimSpace(value) == "":
			problems = append(problems, name+" must not be empty")
		case utf8.RuneCountInString(value) > limit:
			problems = append(problems, fmt.Sprintf("%s must be at most %d characters, not %d", name, limit, utf8.RuneCountInString(value)))
		}
		if strings.ContainsAny(value, "<>") {
			problems = append(problems, name+" must be plain text without HTML")
		}
		if unknown := sms.UnknownPlaceholders(value); len(unknown) > 0 {
			problems = append(problems, fmt.Sprintf("%s: only %s may be used as a placeholder, not %v", name, sms.Placeholder, unknown))
		}
	}

	check("subject", b.Subject, 78)
	check("preheader", b.Preheader, 110)
	check("headline", b.Headline, 90)
	if len(b.Paragraphs) == 0 || len(b.Paragraphs) > 5 {
		problems = append(problems, fmt.Sprintf("write 1 to 5 paragraphs, not %d", len(b.Paragraphs)))
	}
	for i, p := range b.Paragraphs {
		check(fmt.Sprintf("paragraphs[%d]", i), p, 600)
	}
	check("cta.label", b.CTA.Label, 30)
	if !br.AllowsLink(b.CTA.URL) {
		problems = append(problems, fmt.Sprintf("cta.url must be an https address on %s, not %q", br.SiteURL, b.CTA.URL))
	}

	return problems
}

func request(in Input, channelNote string) string {
	plan, _ := json.MarshalIndent(in.Plan, "", "  ")

	return fmt.Sprintf("Brand: %s\n%s\n\nApproved campaign plan:\n%s", in.Brand.Name, channelNote, plan)
}

func revision(hasPrevious bool, previous any, feedback string) string {
	if !hasPrevious {
		return llm.Revision(nil, feedback)
	}

	return llm.Revision(previous, feedback)
}

func mustSchema(raw []byte) map[string]any {
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		panic(fmt.Sprintf("content: invalid schema: %v", err))
	}

	return schema
}
