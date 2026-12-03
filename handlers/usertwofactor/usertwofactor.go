// Package usertwofactor lets the admin turn off a user's two-factor authentication,
// for a user who lost both their phone and their recovery codes.
package usertwofactor

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/audit"
	"app/handlers/twofactor"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := twofactor.Clear(ctx, &user); err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{EntityType: audit.User, EntityID: user.ID, Action: "two_factor.reset", Actor: models.ByUser})
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", user.Name+" için iki adımlı doğrulama kapatıldı.")

	return web.RedirectRoute("users.edit", "user", user.ID)
}
