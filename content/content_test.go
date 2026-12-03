package content_test

import (
	"strings"
	"testing"

	"app/brand"
	"app/content"
	"app/sms"
)

var audience = sms.AudienceOf([]string{"Ali", "Mustafa"})

func TestCheckSMS(t *testing.T) {
	optOut := brand.Defaults.SMSOptOut

	cases := []struct {
		name string
		body string
		want string
	}{
		{"a short GSM-7 message", "Demo Magaza: {{ad}}, kis setlerinde %20 indirim! Kod KIS20.", ""},
		{"a short Turkish message", "Demo Mağaza: Kış setlerinde %20 indirim! Kod KIS20, 15 Aralık'a kadar.", ""},
		{"empty", "  ", "must not be empty"},
		{"an unknown placeholder", "Merhaba {{ad}}, kodun {{kod}}", "not [{{kod}}]"},
		{"the name twice", "{{ad}} {{ad}}", "at most once"},
		{"its own opt-out", "Indirim basladi. RET yazip 3333'e gonder", "do not write the opt-out"},
		{"three UCS-2 parts", "Kış " + strings.Repeat("indirim ", 15), "it must fit in 2 parts"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			problems := strings.Join(content.CheckSMS(c.body, optOut, audience), "; ")
			if c.want == "" && problems != "" {
				t.Errorf("problems = %q, want none", problems)
			}
			if c.want != "" && !strings.Contains(problems, c.want) {
				t.Errorf("problems = %q, want one mentioning %q", problems, c.want)
			}
		})
	}
}

func TestCheckSMSExplainsTheSizeWithTheLongestName(t *testing.T) {
	problems := strings.Join(content.CheckSMS("{{ad}}, kış "+strings.Repeat("indirimi ", 14), brand.Defaults.SMSOptOut, audience), "; ")

	for _, want := range []string{`longest first name "Mustafa"`, "UCS2", "UCS-2 because of ı ş"} {
		if !strings.Contains(problems, want) {
			t.Errorf("problems = %q, want %q", problems, want)
		}
	}
}

func TestCheckEmail(t *testing.T) {
	valid := content.EmailBlocks{
		Subject: "Kış setlerinde %20 indirim", Preheader: "KIS20 koduyla 15 Aralık'a kadar",
		Headline: "{{ad}}, kış bakımı zamanı", Paragraphs: []string{"Setlerde %20 indirim."},
		CTA: content.CTA{Label: "Setleri keşfet", URL: "https://shop.example.com/kis"},
	}

	cases := []struct {
		name   string
		change func(*content.EmailBlocks)
		want   string
	}{
		{"valid", func(*content.EmailBlocks) {}, ""},
		{"a subdomain link", func(b *content.EmailBlocks) { b.CTA.URL = "https://kampanya.shop.example.com/kis" }, ""},
		{"a long subject", func(b *content.EmailBlocks) { b.Subject = strings.Repeat("a", 79) }, "subject must be at most 78"},
		{"HTML in a paragraph", func(b *content.EmailBlocks) { b.Paragraphs = []string{"<b>indirim</b>"} }, "plain text without HTML"},
		{"no paragraphs", func(b *content.EmailBlocks) { b.Paragraphs = nil }, "1 to 5 paragraphs"},
		{"an unknown placeholder", func(b *content.EmailBlocks) { b.Headline = "{{isim}} merhaba" }, "not [{{isim}}]"},
		{"a link elsewhere", func(b *content.EmailBlocks) { b.CTA.URL = "https://evil.example/kis" }, "cta.url must be an https address"},
		{"an http link", func(b *content.EmailBlocks) { b.CTA.URL = "http://shop.example.com/kis" }, "cta.url must be an https address"},
		{"a look-alike domain", func(b *content.EmailBlocks) { b.CTA.URL = "https://shop.example.com.evil.example/" }, "cta.url"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			blocks := valid
			blocks.Paragraphs = append([]string(nil), valid.Paragraphs...)
			c.change(&blocks)
			problems := strings.Join(content.CheckEmail(blocks, brand.Defaults), "; ")
			if c.want == "" && problems != "" {
				t.Errorf("problems = %q, want none", problems)
			}
			if c.want != "" && !strings.Contains(problems, c.want) {
				t.Errorf("problems = %q, want one mentioning %q", problems, c.want)
			}
		})
	}
}
