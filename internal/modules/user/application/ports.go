package application

import (
	"context"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"
	"github.com/google/uuid"
)

type ListQuery struct {
	Search     string
	SortBy     string
	Descending bool
	Limit      int
	Offset     int
}

type Repository interface {
	Create(ctx context.Context, user domain.User) error
	FindByID(ctx context.Context, id uuid.UUID) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	List(ctx context.Context, query ListQuery) ([]domain.User, int64, error)
	UpdateProfile(ctx context.Context, user domain.User) error
	MarkVerified(ctx context.Context, id uuid.UUID) error
	ReplacePassword(ctx context.Context, id uuid.UUID, currentHash, newHash string) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Matches(hash, plain string) bool
}
