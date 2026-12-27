package http

import (
	"net/http"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/contract"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/httpx"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router gin.IRouter, guard httpx.Guard) {
	auth := router.Group("/api/auth")
	auth.POST("/register", h.register)
	auth.POST("/login", h.login)
	auth.POST("/refresh", h.refresh)
	auth.POST("/logout", guard.Authenticated(), h.logout)
	auth.POST("/send-verification-email", h.sendVerificationEmail)
	auth.POST("/verify-email", h.verifyEmail)
	auth.POST("/send-password-reset", h.sendPasswordReset)
	auth.POST("/reset-password", h.resetPassword)
}

func (h *Handler) register(ctx *gin.Context) {
	request, ok := httpx.Bind[UserCreateRequest](ctx)
	if !ok {
		return
	}

	account, err := h.service.Register(ctx.Request.Context(), contract.Registration{
		Name:       request.Name,
		Email:      request.Email,
		TelpNumber: request.TelpNumber,
		Password:   request.Password,
	})
	if err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageRegisterFailed, err)
		return
	}
	httpx.OK(ctx, messageRegistered, toAccountResponse(account))
}

func (h *Handler) login(ctx *gin.Context) {
	request, ok := httpx.Bind[UserLoginRequest](ctx)
	if !ok {
		return
	}

	pair, err := h.service.Login(ctx.Request.Context(), request.Email, request.Password)
	if err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageLoginFailed, err)
		return
	}
	httpx.OK(ctx, messageLoggedIn, toTokenResponse(pair))
}

func (h *Handler) refresh(ctx *gin.Context) {
	request, ok := httpx.Bind[RefreshTokenRequest](ctx)
	if !ok {
		return
	}

	pair, err := h.service.Refresh(ctx.Request.Context(), request.RefreshToken)
	if err != nil {
		httpx.Fail(ctx, http.StatusUnauthorized, messageRefreshFailed, err)
		return
	}
	httpx.OK(ctx, messageRefreshed, toTokenResponse(pair))
}

func (h *Handler) logout(ctx *gin.Context) {
	userID, err := uuid.Parse(httpx.CurrentPrincipal(ctx).UserID)
	if err != nil {
		httpx.Fail(ctx, http.StatusUnauthorized, messageLogoutFailed, domain.ErrTokenInvalid)
		return
	}

	if err := h.service.Logout(ctx.Request.Context(), userID); err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageLogoutFailed, err)
		return
	}
	httpx.OK(ctx, messageLoggedOut, nil)
}

func (h *Handler) sendVerificationEmail(ctx *gin.Context) {
	request, ok := httpx.Bind[SendVerificationEmailRequest](ctx)
	if !ok {
		return
	}

	if err := h.service.SendVerificationEmail(ctx.Request.Context(), request.Email); err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageVerificationFailed, err)
		return
	}
	httpx.OK(ctx, messageVerificationSent, nil)
}

func (h *Handler) verifyEmail(ctx *gin.Context) {
	request, ok := httpx.Bind[VerifyEmailRequest](ctx)
	if !ok {
		return
	}

	account, err := h.service.VerifyEmail(ctx.Request.Context(), request.Token)
	if err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageVerifyFailed, err)
		return
	}
	httpx.OK(ctx, messageVerified, VerifyEmailResponse{Email: account.Email, IsVerified: account.IsVerified})
}

func (h *Handler) sendPasswordReset(ctx *gin.Context) {
	request, ok := httpx.Bind[SendPasswordResetRequest](ctx)
	if !ok {
		return
	}

	if err := h.service.SendPasswordReset(ctx.Request.Context(), request.Email); err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageResetSendFailed, err)
		return
	}
	httpx.OK(ctx, messageResetSent, nil)
}

func (h *Handler) resetPassword(ctx *gin.Context) {
	request, ok := httpx.Bind[ResetPasswordRequest](ctx)
	if !ok {
		return
	}

	if err := h.service.ResetPassword(ctx.Request.Context(), request.Token, request.NewPassword); err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageResetFailed, err)
		return
	}
	httpx.OK(ctx, messageReset, nil)
}
