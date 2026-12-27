package domain

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/google/uuid"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

type User struct {
	ID           uuid.UUID
	Name         string
	Email        string
	TelpNumber   string
	PasswordHash string
	Role         Role
	ImageURL     string
	IsVerified   bool
}

type ProfileChange struct {
	Name       string
	Email      string
	TelpNumber string
}

func New(name, email, telpNumber, passwordHash string) User {
	return User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		TelpNumber:   telpNumber,
		PasswordHash: passwordHash,
		Role:         RoleUser,
	}
}

func (u User) WithProfile(change ProfileChange) User {
	if change.Name != "" {
		u.Name = change.Name
	}
	if change.Email != "" {
		u.Email = change.Email
	}
	if change.TelpNumber != "" {
		u.TelpNumber = change.TelpNumber
	}
	return u
}

func (u User) CredentialVersion() string {
	sum := sha256.Sum256([]byte(u.PasswordHash))
	return hex.EncodeToString(sum[:16])
}
