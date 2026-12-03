// Package themerestores brings back an earlier revision of a theme, as a new revision.
package themerestores

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/theme"
)

func Store(r *web.Request) *web.Response {
	t, err := model.FromRoute[models.BrandTheme](r, "theme")
	if err != nil {
		return web.Fail(err)
	}
	revisionID, err := r.PathInt("revision")
	if err != nil {
		return web.Fail(err)
	}

	if err := theme.Restore(r, &t, revisionID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sürüm #"+strconv.FormatInt(revisionID, 10)+" geri yüklendi.")

	return web.RedirectRoute("themes.edit", "theme", t.ID)
}
