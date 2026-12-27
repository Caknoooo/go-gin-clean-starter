package app

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/adapter/notification"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/adapter/token"
	authapp "github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/user"
	userapp "github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/httpx"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/mailer"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/password"
	"github.com/gin-gonic/gin"
)

type Module interface {
	RegisterRoutes(router gin.IRouter, guard httpx.Guard)
}

type Stores struct {
	Users      userapp.Repository
	Sessions   authapp.SessionRepository
	Transactor authapp.Transactor
	Ready      func(context.Context) error
}

func NewHandler(cfg config.Config, logger *slog.Logger, stores Stores, sender mailer.Sender) (http.Handler, error) {
	router, err := httpx.NewRouter(cfg.HTTP, logger, stores.Ready)
	if err != nil {
		return nil, err
	}

	tokens := token.NewJWT(cfg.JWT)
	guard := httpx.NewGuard(tokens)

	users := user.New(stores.Users, password.Bcrypt{})
	modules := []Module{
		users,
		auth.New(authapp.Dependencies{
			Accounts:   users.Accounts(),
			Sessions:   stores.Sessions,
			Tokens:     tokens,
			Notifier:   notification.NewEmail(sender),
			Transactor: stores.Transactor,
			RefreshTTL: cfg.JWT.RefreshTTL,
		}),
	}
	for _, module := range modules {
		module.RegisterRoutes(router, guard)
	}
	return router, nil
}

func Seed(ctx context.Context, stores Stores) (int, error) {
	return user.New(stores.Users, password.Bcrypt{}).Seed(ctx)
}
