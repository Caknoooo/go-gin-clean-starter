package domain

import "github.com/google/uuid"

type Purpose string

const (
	PurposeAccess        Purpose = "access"
	PurposeVerification  Purpose = "verification"
	PurposePasswordReset Purpose = "password_reset"
)

type Claims struct {
	UserID            uuid.UUID
	Role              string
	Purpose           Purpose
	CredentialVersion string
}
