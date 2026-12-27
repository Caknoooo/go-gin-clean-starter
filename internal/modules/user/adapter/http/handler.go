package http

import (
	"net/http"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/httpx"
	"github.com/Caknoooo/go-pagination"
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
	admin := string(domain.RoleAdmin)

	users := router.Group("/api/user", guard.Authenticated())
	users.GET("", guard.HasRole(admin), h.list)
	users.GET("/me", h.me)
	users.PUT("/:id", guard.SelfOrRole("id", admin), h.update)
	users.DELETE("/:id", guard.SelfOrRole("id", admin), h.delete)
}

func (h *Handler) list(ctx *gin.Context) {
	page := pagination.BindPagination(ctx)
	users, total, err := h.service.List(ctx.Request.Context(), application.ListQuery{
		Search:     page.Search,
		SortBy:     page.Sort,
		Descending: page.Order == "desc",
		Limit:      page.GetLimit(),
		Offset:     page.GetOffset(),
	})
	if err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageFetchFailed, err)
		return
	}

	data := make([]UserResponse, 0, len(users))
	for _, user := range users {
		data = append(data, toResponse(user))
	}
	ctx.JSON(http.StatusOK, pagination.NewPaginatedResponse(
		http.StatusOK, messageListed, data, pagination.CalculatePagination(page, total),
	))
}

func (h *Handler) me(ctx *gin.Context) {
	id, ok := parseID(ctx, httpx.CurrentPrincipal(ctx).UserID, messageFetchFailed)
	if !ok {
		return
	}

	user, err := h.service.Get(ctx.Request.Context(), id)
	if err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageFetchFailed, err)
		return
	}
	httpx.OK(ctx, messageFetched, toResponse(user))
}

func (h *Handler) update(ctx *gin.Context) {
	request, ok := httpx.Bind[UserUpdateRequest](ctx)
	if !ok {
		return
	}
	id, ok := parseID(ctx, ctx.Param("id"), messageUpdateFailed)
	if !ok {
		return
	}

	user, err := h.service.UpdateProfile(ctx.Request.Context(), id, domain.ProfileChange{
		Name:       request.Name,
		Email:      request.Email,
		TelpNumber: request.TelpNumber,
	})
	if err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageUpdateFailed, err)
		return
	}
	httpx.OK(ctx, messageUpdated, toUpdateResponse(user))
}

func (h *Handler) delete(ctx *gin.Context) {
	id, ok := parseID(ctx, ctx.Param("id"), messageDeleteFailed)
	if !ok {
		return
	}

	if err := h.service.Delete(ctx.Request.Context(), id); err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, messageDeleteFailed, err)
		return
	}
	httpx.OK(ctx, messageDeleted, nil)
}

func parseID(ctx *gin.Context, raw, message string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	if err != nil {
		httpx.Fail(ctx, http.StatusBadRequest, message, domain.ErrNotFound)
		return uuid.Nil, false
	}
	return id, true
}
