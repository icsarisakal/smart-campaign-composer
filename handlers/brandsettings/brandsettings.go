// Package brandsettings is the settings panel for the brand details content uses.
package brandsettings

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/brand"
	"app/models"
	"app/sms"
)

func Edit(r *web.Request) *web.Response {
	settings, err := brand.Load(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Brand", inertia.Props{
		"settings": settings,
		"optOut":   sms.Measure(" " + settings.SMSOptOut),
	})
}

type UpdateBrand struct {
	Name           string `json:"name"`
	SiteURL        string `json:"site_url"`
	SMSOptOut      string `json:"sms_opt_out"`
	UnsubscribeURL string `json:"unsubscribe_url"`
}

func (f *UpdateBrand) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.SiteURL, rule.Required, rule.URLSchemes("https")),
		rule.Field(&f.SMSOptOut, rule.Required, rule.Max(80)),
		rule.Field(&f.UnsubscribeURL, rule.Required, rule.URLSchemes("https")),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateBrand]()
	if err != nil {
		return web.Fail(err)
	}

	// A single UCS-2 character in the opt-out text would halve every SMS's budget...
	if info := sms.Measure(form.SMSOptOut); info.Encoding == models.UCS2 {
		return web.Invalid("sms_opt_out", "Ret metni GSM-7 dışında karakter içeriyor ("+strings.Join(info.NonGSM, " ")+
			"); bu her SMS'i 70 karakterlik UCS-2'ye düşürür. Bu harfleri ASCII karşılıklarıyla yazın.")
	}

	err = brand.Save(r, brand.Settings{
		Name:           form.Name,
		SiteURL:        strings.TrimRight(form.SiteURL, "/"),
		SMSOptOut:      strings.TrimSpace(form.SMSOptOut),
		UnsubscribeURL: form.UnsubscribeURL,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Marka ayarları kaydedildi.")

	return web.RedirectRoute("settings.brand.edit")
}
