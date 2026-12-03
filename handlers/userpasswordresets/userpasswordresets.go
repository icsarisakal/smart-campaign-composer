// Package userpasswordresets lets the admin give a user a new temporary password, for
// a forgotten password or an e-mail that never arrived. The user's sessions end.
package userpasswordresets

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/audit"
	"app/handlers/users"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == r.User[models.User]().ID {
		inertia.Flash(r, "error", "Kendi şifrenizi Hesabım sayfasından değiştirin.")
		return web.Back()
	}

	password := access.TemporaryPassword()
	hashed, err := hash.Make(r, password)
	if err != nil {
		return web.Fail(err)
	}
	expires := date.Now(r).Add(access.TemporaryPasswordTTL)
	err = db.Transaction(r, func(ctx context.Context) error {
		// A new hash signs the user out everywhere: sessions keep a fingerprint of it.
		err := model.Update(ctx, &user, db.Values{
			"password": hashed, "must_change_password": true, "password_expires_at": expires, "remember_token": nil,
		})
		if err != nil {
			return err
		}

		return audit.Record(ctx, audit.Entry{EntityType: audit.User, EntityID: user.ID, Action: "password.reset", Actor: models.ByUser})
	})
	if err != nil {
		return web.Fail(err)
	}

	users.SendTemporaryPassword(r, &user, password, expires, true)

	return web.RedirectRoute("users.edit", "user", user.ID)
}
