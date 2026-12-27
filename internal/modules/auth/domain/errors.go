package domain

import "github.com/Caknoooo/go-gin-clean-starter/internal/shared/fault"

var (
	ErrEmailNotFound          = fault.New("email not found")
	ErrInvalidCredentials     = fault.New("invalid credentials")
	ErrAccountAlreadyVerified = fault.New("account already verified")
	ErrTokenInvalid           = fault.New("token invalid")
	ErrPasswordResetToken     = fault.New("password reset token invalid")
	ErrRefreshTokenNotFound   = fault.New("refresh token not found")
	ErrRefreshTokenExpired    = fault.New("refresh token expired")
)
