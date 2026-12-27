package application

import (
	"context"
	"errors"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/contract"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"
	"github.com/google/uuid"
)

var _ contract.Accounts = (*Accounts)(nil)

type Accounts struct {
	users  Repository
	hasher PasswordHasher
}

func NewAccounts(users Repository, hasher PasswordHasher) *Accounts {
	return &Accounts{users: users, hasher: hasher}
}

func (a *Accounts) Register(ctx context.Context, registration contract.Registration) (contract.Account, error) {
	_, err := a.users.FindByEmail(ctx, registration.Email)
	if err == nil {
		return contract.Account{}, contract.ErrEmailTaken
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return contract.Account{}, err
	}

	hash, err := a.hasher.Hash(registration.Password)
	if err != nil {
		return contract.Account{}, err
	}
	user := domain.New(registration.Name, registration.Email, registration.TelpNumber, hash)
	return toAccount(user, a.users.Create(ctx, user))
}

func (a *Accounts) Authenticate(ctx context.Context, email, password string) (contract.Account, error) {
	user, err := a.users.FindByEmail(ctx, email)
	if err == nil && !a.hasher.Matches(user.PasswordHash, password) {
		err = domain.ErrWrongPassword
	}
	return toAccount(user, err)
}

func (a *Accounts) FindByID(ctx context.Context, id uuid.UUID) (contract.Account, error) {
	return toAccount(a.users.FindByID(ctx, id))
}

func (a *Accounts) FindByEmail(ctx context.Context, email string) (contract.Account, error) {
	return toAccount(a.users.FindByEmail(ctx, email))
}

func (a *Accounts) MarkVerified(ctx context.Context, id uuid.UUID) (contract.Account, error) {
	if err := a.users.MarkVerified(ctx, id); err != nil {
		return contract.Account{}, toContractError(err)
	}
	return a.FindByID(ctx, id)
}

func (a *Accounts) ChangePassword(ctx context.Context, id uuid.UUID, credentialVersion, newPassword string) error {
	user, err := a.users.FindByID(ctx, id)
	if err != nil {
		return toContractError(err)
	}
	if user.CredentialVersion() != credentialVersion {
		return contract.ErrCredentialChanged
	}

	hash, err := a.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	return toContractError(a.users.ReplacePassword(ctx, id, user.PasswordHash, hash))
}

func toAccount(user domain.User, err error) (contract.Account, error) {
	if err != nil {
		return contract.Account{}, toContractError(err)
	}
	return contract.Account{
		ID:                user.ID,
		Name:              user.Name,
		Email:             user.Email,
		TelpNumber:        user.TelpNumber,
		Role:              string(user.Role),
		ImageURL:          user.ImageURL,
		IsVerified:        user.IsVerified,
		CredentialVersion: user.CredentialVersion(),
	}, nil
}

func toContractError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return contract.ErrAccountNotFound
	case errors.Is(err, domain.ErrEmailTaken):
		return contract.ErrEmailTaken
	case errors.Is(err, domain.ErrWrongPassword):
		return contract.ErrWrongPassword
	case errors.Is(err, domain.ErrCredentialChanged):
		return contract.ErrCredentialChanged
	default:
		return err
	}
}
