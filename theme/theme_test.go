package theme_test

import (
	"strings"
	"testing"
	"time"

	"app/brand"
	"app/theme"
)

func TestTheDefaultThemeIsValid(t *testing.T) {
	if problems := theme.Validate(theme.DefaultHTML, theme.DefaultCSS); len(problems) > 0 {
		t.Errorf("default theme problems: %v", problems)
	}
}

func TestValidate(t *testing.T) {
	without := func(old string) string { return strings.Replace(theme.DefaultHTML, old, "", 1) }
	with := func(extra string) string { return strings.Replace(theme.DefaultHTML, "</body>", extra+"</body>", 1) }

	cases := []struct {
		name string
		html string
		css  string
		want string
	}{
		{"a script", with("<script>alert(1)</script>"), "", "must not contain"},
		{"an event handler", with(`<img src="https://x.example/a.png" onerror="alert(1)">`), "", "must not contain"},
		{"a javascript link", with(`<a href="javascript:alert(1)">x</a>`), "", "must not contain"},
		{"a form", with(`<form action="https://x.example"></form>`), "", "must not contain"},
		{"a meta refresh", with(`<meta http-equiv="refresh" content="0">`), "", "must not contain"},
		{"an @import", theme.DefaultHTML, "@import url(https://x.example/a.css);", `must not contain "@import"`},
		{"a closing style tag in css", theme.DefaultHTML, "a{}</style><script>", "must not contain"},
		{"no unsubscribe link", without(`<a href="{{.UnsubscribeURL}}">Abonelikten çık</a>`), "", "{{.UnsubscribeURL}}"},
		{"no call to action", without(`<a class="button" href="{{.CTAURL}}">{{.CTALabel}}</a>`), "", "{{.CTAURL}}"},
		{"no paragraphs", without("{{range .Paragraphs}}"), "", "does not render"},
		{"an unknown field", with("{{.Coupon}}"), "", "does not render"},
		{"empty", "", "", "must not be empty"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			problems := strings.Join(theme.Validate(c.html, c.css), "; ")
			if !strings.Contains(problems, c.want) {
				t.Errorf("problems = %q, want one mentioning %q", problems, c.want)
			}
		})
	}
}

func TestRenderEscapesContent(t *testing.T) {
	data := theme.SampleData(brand.Defaults, time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC))
	data.Headline = `<script>alert("x")</script> & {{ad}}`

	out, err := theme.Render(theme.DefaultHTML, theme.DefaultCSS, data)
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(out, "<script>") {
		t.Error("rendered e-mail contains a script tag from the content")
	}
	if !strings.Contains(out, "&lt;script&gt;") || !strings.Contains(out, "{{ad}}") {
		t.Error("the headline should be escaped and keep the {{ad}} placeholder for the sender")
	}
	if !strings.Contains(out, brand.Defaults.UnsubscribeURL) || !strings.Contains(out, ".button") {
		t.Error("rendered e-mail lacks the unsubscribe link or the stylesheet")
	}
}
