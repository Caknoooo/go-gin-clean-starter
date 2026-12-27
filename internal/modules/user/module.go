package user

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/adapter/http"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/contract"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/domain"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

//go:embed seeds.json
var seeds []byte

type Module struct {
	service  *application.Service
	accounts *application.Accounts
	handler  *http.Handler
}

func New(users application.Repository, hasher application.PasswordHasher) *Module {
	service := application.NewService(users, hasher)
	return &Module{
		service:  service,
		accounts: application.NewAccounts(users, hasher),
		handler:  http.NewHandler(service),
	}
}

func (m *Module) Accounts() contract.Accounts {
	return m.accounts
}

func (m *Module) RegisterRoutes(router gin.IRouter, guard httpx.Guard) {
	m.handler.RegisterRoutes(router, guard)
}

func (m *Module) Seed(ctx context.Context) (int, error) {
	var rows []struct {
		Name       string      `json:"name"`
		Email      string      `json:"email"`
		TelpNumber string      `json:"telp_number"`
		Password   string      `json:"password"`
		Role       domain.Role `json:"role"`
		IsVerified bool        `json:"is_verified"`
	}
	if err := json.Unmarshal(seeds, &rows); err != nil {
		return 0, err
	}

	users := make([]application.SeedUser, 0, len(rows))
	for _, row := range rows {
		users = append(users, application.SeedUser(row))
	}
	return m.service.Seed(ctx, users)
}
