// Package brand holds the brand details that content and e-mail themes use, edited in
// the settings panel.
package brand

import (
	"context"
	"net/url"
	"strings"

	"app/settings"
)

const settingsKey = "brand"

type Settings struct {
	Name string `json:"name"`
	// SiteURL is the brand's site; e-mail CTA links must point to its host.
	SiteURL string `json:"site_url"`
	// SMSOptOut ends every campaign SMS. Keep it in GSM-7 so it does not turn the
	// message into UCS-2.
	SMSOptOut string `json:"sms_opt_out"`
	// UnsubscribeURL is the base of every e-mail's unsubscribe link.
	UnsubscribeURL string `json:"unsubscribe_url"`
}

var Defaults = Settings{
	Name:           "Demo Mağaza",
	SiteURL:        "https://shop.example.com",
	SMSOptOut:      "Iptal icin RET yazip 3333'e gonderin.",
	UnsubscribeURL: "https://shop.example.com/abonelik/iptal",
}

func Load(ctx context.Context) (Settings, error) {
	return settings.Load(ctx, settingsKey, Defaults)
}

func Save(ctx context.Context, s Settings) error {
	return settings.Save(ctx, settingsKey, s)
}

// AllowsLink reports whether link is an https address on the brand's site or one of
// its subdomains.
func (s Settings) AllowsLink(link string) bool {
	site, err := url.Parse(s.SiteURL)
	if err != nil || site.Hostname() == "" {
		return false
	}
	target, err := url.Parse(link)
	if err != nil || target.Scheme != "https" {
		return false
	}

	host, siteHost := strings.ToLower(target.Hostname()), strings.ToLower(site.Hostname())

	return host == siteHost || strings.HasSuffix(host, "."+siteHost)
}
