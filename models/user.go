package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type User struct {
	ID                 int64                      `json:"id"`
	Name               string                     `json:"name"`
	Email              string                     `json:"email"`
	EmailVerifiedAt    *time.Time                 `json:"email_verified_at"`
	Password           string                     `json:"-"`
	RememberToken      *string                    `json:"-"`
	IsAdmin            bool                       `json:"is_admin"`
	Permissions        db.JSON[[]Permission]      `json:"permissions"`
	MustChangePassword bool                       `json:"must_change_password"`
	PasswordExpiresAt  *time.Time                 `json:"password_expires_at"`
	TwoFactorSecret    *crypt.Encrypted[string]   `json:"-"`
	TwoFactorRecovery  *crypt.Encrypted[[]string] `json:"-" db:"two_factor_recovery_codes"`
	TwoFactorConfirmed *time.Time                 `json:"two_factor_confirmed_at" db:"two_factor_confirmed_at"`
	TwoFactorLastStep  *int64                     `json:"-"`
	LastLoginAt        *time.Time                 `json:"last_login_at"`
	DeactivatedAt      *time.Time                 `json:"deactivated_at"`
	CreatedAt          time.Time                  `json:"created_at"`
	UpdatedAt          time.Time                  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

// TwoFactorEnabled reports whether a login also needs a code from the user's
// authenticator app. A secret without a confirmation is a setup still in progress.
func (u User) TwoFactorEnabled() bool {
	return u.TwoFactorSecret != nil && u.TwoFactorConfirmed != nil
}

// Has reports whether the user may use a part of the application. The admin may use
// every part; everyone else holds the permissions the admin gave them.
func (u *User) Has(p Permission) bool {
	return u.IsAdmin || slices.Contains(u.Permissions.V, p)
}

// Granted lists the user's permissions, every one for the admin.
func (u *User) Granted() []Permission {
	if u.IsAdmin {
		return AllPermissions()
	}

	return u.Permissions.V
}

// Allowed is the policy behind every protected route: the user holds p.
func Allowed(p Permission) auth.Ability[User] {
	return func(user *User) error {
		if user.Has(p) {
			return nil
		}

		return auth.Deny("Bu işlem için yetkiniz yok: " + p.Label())
	}
}

// ManageUsers is the admin's alone.
func ManageUsers() auth.Ability[User] {
	return func(user *User) error {
		if user.IsAdmin {
			return nil
		}

		return auth.Deny("Kullanıcıları yalnızca yönetici yönetebilir.")
	}
}

// Users finds users for sign-in and for each signed-in request. A deactivated user
// cannot sign in, and one who was signed in is signed out on the next request.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereNull("deactivated_at").Find(ctx, id)

	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereNull("deactivated_at").Where("email", "=", email).First(ctx)

	return auth.Found(&user, err)
}
