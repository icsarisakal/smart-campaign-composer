package mails

import "go.laravel.com/mail"

// TemporaryPassword gives a new user, or one whose password an admin reset, a one-time
// password. It is sent at once, never queued: a queued e-mail would keep the password
// in the jobs table.
type TemporaryPassword struct {
	Name      string
	Email     string
	Password  string
	Inviter   string
	ExpiresAt string
	Reset     bool
}

func (m TemporaryPassword) Build() mail.Message {
	subject := "Hesabınız açıldı: geçici şifreniz"
	if m.Reset {
		subject = "Şifreniz sıfırlandı: geçici şifreniz"
	}

	return mail.Message{Subject: subject, View: "mails.temporary-password", Data: m}
}
