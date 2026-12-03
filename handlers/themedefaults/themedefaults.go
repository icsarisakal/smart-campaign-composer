// Package themedefaults makes a theme the one new campaigns use.
package themedefaults

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.BrandTheme](r, "theme")
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.BrandTheme]().WhereEq("is_default", true).Update(ctx, db.Values{"is_default": false}); err != nil {
			return err
		}
		return model.Update(ctx, &t, db.Values{"is_default": true})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "\""+t.Name+"\" varsayılan tema oldu.")

	return web.RedirectRoute("themes.index")
}
