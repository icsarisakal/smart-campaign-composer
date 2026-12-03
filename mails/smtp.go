// Package mails holds the application's e-mails and the SMTP transport they go out
// through. Laravel Go ships Resend, SES and log mailers; local development and the
// compose stack deliver to Mailpit over plain SMTP instead.
package mails

import (
	"context"
	"fmt"
	"net"
	"net/smtp"
	"strconv"

	"go.laravel.com/mail"
)

// SMTP delivers e-mail to an SMTP server without authentication or TLS, as Mailpit
// accepts it. It is meant for the local stack, not for a public mail server.
type SMTP struct {
	Host string
	Port int
}

func (s SMTP) Send(ctx context.Context, email *mail.Email) error {
	message, err := email.MIME(ctx)
	if err != nil {
		return err
	}

	var recipients []string
	for _, group := range [][]mail.Address{email.To, email.CC, email.BCC} {
		for _, address := range group {
			recipients = append(recipients, address.Email)
		}
	}

	addr := net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	if err := smtp.SendMail(addr, nil, email.From.Email, recipients, message); err != nil {
		return fmt.Errorf("smtp %s: %w", addr, err)
	}

	return nil
}
