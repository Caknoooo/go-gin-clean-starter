package notification

import (
	"context"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/mailer"
)

var _ application.Notifier = (*Email)(nil)

type Email struct {
	sender mailer.Sender
}

func NewEmail(sender mailer.Sender) *Email {
	return &Email{sender: sender}
}

func (e *Email) SendVerification(ctx context.Context, email, token string) error {
	return e.sender.Send(ctx, mailer.Message{
		To:      email,
		Subject: "Email Verification",
		Body:    "Please verify your email using this token: " + token,
	})
}

func (e *Email) SendPasswordReset(ctx context.Context, email, token string) error {
	return e.sender.Send(ctx, mailer.Message{
		To:      email,
		Subject: "Password Reset",
		Body:    "Please reset your password using this token: " + token,
	})
}
