package http

import (
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/contract"
)

const (
	messageRegistered         = "success create user"
	messageLoggedIn           = "success login"
	messageRefreshed          = "success refresh token"
	messageLoggedOut          = "success logout"
	messageVerificationSent   = "success send verification email"
	messageVerified           = "success verify email"
	messageResetSent          = "success send password reset"
	messageReset              = "success reset password"
	messageRegisterFailed     = "failed create user"
	messageLoginFailed        = "failed login"
	messageRefreshFailed      = "failed refresh token"
	messageLogoutFailed       = "failed logout"
	messageVerificationFailed = "failed proses request"
	messageVerifyFailed       = "failed verify email"
	messageResetSendFailed    = "failed send password reset"
	messageResetFailed        = "failed reset password"
)

type (
	UserCreateRequest struct {
		Name       string `json:"name" form:"name" binding:"required,min=2,max=100"`
		TelpNumber string `json:"telp_number" form:"telp_number" binding:"omitempty,min=8,max=20"`
		Email      string `json:"email" form:"email" binding:"required,email"`
		Password   string `json:"password" form:"password" binding:"required,min=8"`
	}

	UserLoginRequest struct {
		Email    string `json:"email" form:"email" binding:"required"`
		Password string `json:"password" form:"password" binding:"required"`
	}

	RefreshTokenRequest struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	SendVerificationEmailRequest struct {
		Email string `json:"email" form:"email" binding:"required"`
	}

	VerifyEmailRequest struct {
		Token string `json:"token" form:"token" binding:"required"`
	}

	SendPasswordResetRequest struct {
		Email string `json:"email" binding:"required,email"`
	}

	ResetPasswordRequest struct {
		Token       string `json:"token" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}

	AccountResponse struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Email      string `json:"email"`
		TelpNumber string `json:"telp_number"`
		Role       string `json:"role"`
		ImageUrl   string `json:"image_url"`
		IsVerified bool   `json:"is_verified"`
	}

	TokenResponse struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		Role         string `json:"role"`
	}

	VerifyEmailResponse struct {
		Email      string `json:"email"`
		IsVerified bool   `json:"is_verified"`
	}
)

func toAccountResponse(account contract.Account) AccountResponse {
	return AccountResponse{
		ID:         account.ID.String(),
		Name:       account.Name,
		Email:      account.Email,
		TelpNumber: account.TelpNumber,
		Role:       account.Role,
		ImageUrl:   account.ImageURL,
		IsVerified: account.IsVerified,
	}
}

func toTokenResponse(pair application.TokenPair) TokenResponse {
	return TokenResponse(pair)
}
