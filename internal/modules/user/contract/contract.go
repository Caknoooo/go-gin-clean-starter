package contract

import (
	"context"

	"github.com/Caknoooo/go-gin-clean-starter/internal/shared/fault"
	"github.com/google/uuid"
)

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

var (
	ErrAccountNotFound   = fault.New("user not found")
	ErrEmailTaken        = fault.New("email already exist")
	ErrWrongPassword     = fault.New("wrong password")
	ErrCredentialChanged = fault.New("credential has changed")
)

type Account struct {
	ID                uuid.UUID
	Name              string
	Email             string
	TelpNumber        string
	Role              string
	ImageURL          string
	IsVerified        bool
	CredentialVersion string
}

type Registration struct {
	Name       string
	Email      string
	TelpNumber string
	Password   string
}

type Accounts interface {
	Register(ctx context.Context, registration Registration) (Account, error)
	Authenticate(ctx context.Context, email, password string) (Account, error)
	FindByID(ctx context.Context, id uuid.UUID) (Account, error)
	FindByEmail(ctx context.Context, email string) (Account, error)
	MarkVerified(ctx context.Context, id uuid.UUID) (Account, error)
	ChangePassword(ctx context.Context, id uuid.UUID, credentialVersion, newPassword string) error
}
