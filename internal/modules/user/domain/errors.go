package domain

import "github.com/Caknoooo/go-gin-clean-starter/internal/shared/fault"

var (
	ErrNotFound          = fault.New("user not found")
	ErrEmailTaken        = fault.New("email already exist")
	ErrWrongPassword     = fault.New("wrong password")
	ErrCredentialChanged = fault.New("credential has changed")
)
