package application

import (
	"context"
	"errors"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"
	"github.com/google/uuid"
)

type Service struct {
	users  Repository
	hasher PasswordHasher
}

type SeedUser struct {
	Name       string
	Email      string
	TelpNumber string
	Password   string
	Role       domain.Role
	IsVerified bool
}

func NewService(users Repository, hasher PasswordHasher) *Service {
	return &Service{users: users, hasher: hasher}
}

func (s *Service) Get(ctx context.Context, id uuid.UUID) (domain.User, error) {
	return s.users.FindByID(ctx, id)
}

func (s *Service) List(ctx context.Context, query ListQuery) ([]domain.User, int64, error) {
	return s.users.List(ctx, query)
}

func (s *Service) UpdateProfile(ctx context.Context, id uuid.UUID, change domain.ProfileChange) (domain.User, error) {
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		return domain.User{}, err
	}

	updated := user.WithProfile(change)
	if err := s.users.UpdateProfile(ctx, updated); err != nil {
		return domain.User{}, err
	}
	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.users.Delete(ctx, id)
}

func (s *Service) Seed(ctx context.Context, seeds []SeedUser) (int, error) {
	created := 0
	for _, seed := range seeds {
		_, err := s.users.FindByEmail(ctx, seed.Email)
		if err == nil {
			continue
		}
		if !errors.Is(err, domain.ErrNotFound) {
			return created, err
		}

		hash, err := s.hasher.Hash(seed.Password)
		if err != nil {
			return created, err
		}
		user := domain.New(seed.Name, seed.Email, seed.TelpNumber, hash)
		user.Role = seed.Role
		user.IsVerified = seed.IsVerified
		if err := s.users.Create(ctx, user); err != nil {
			return created, err
		}
		created++
	}
	return created, nil
}
