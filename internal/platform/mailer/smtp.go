package mailer

import (
	"context"
	"net/mail"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"gopkg.in/gomail.v2"
)

type Message struct {
	To      string
	Subject string
	Body    string
}

type Sender interface {
	Send(ctx context.Context, message Message) error
}

type SMTP struct {
	dialer *gomail.Dialer
	email  string
	name   string
}

func NewSMTP(cfg config.SMTP) *SMTP {
	name := cfg.SenderName
	if address, err := mail.ParseAddress(cfg.SenderName); err == nil {
		name = address.Name
	}
	return &SMTP{
		dialer: gomail.NewDialer(cfg.Host, cfg.Port, cfg.Email, cfg.Password),
		email:  cfg.Email,
		name:   name,
	}
}

func (s *SMTP) Send(_ context.Context, message Message) error {
	mail := gomail.NewMessage()
	mail.SetAddressHeader("From", s.email, s.name)
	mail.SetHeader("To", message.To)
	mail.SetHeader("Subject", message.Subject)
	mail.SetBody("text/html", message.Body)
	return s.dialer.DialAndSend(mail)
}
