package application

import (
	"context"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/domain"
	"github.com/google/uuid"
)

type SessionRepository interface {
	Create(ctx context.Context, session domain.Session) error
	Consume(ctx context.Context, refreshToken string) (domain.Session, error)
	DeleteByUser(ctx context.Context, userID uuid.UUID) error
}

type TokenManager interface {
	Issue(claims domain.Claims) (string, error)
	Verify(token string, purpose domain.Purpose) (domain.Claims, error)
}

type Notifier interface {
	SendVerification(ctx context.Context, email, token string) error
	SendPasswordReset(ctx context.Context, email, token string) error
}

type Transactor interface {
	WithinTransaction(ctx context.Context, work func(context.Context) error) error
}
