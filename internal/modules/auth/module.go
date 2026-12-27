package auth

import (
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/adapter/http"
	"github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/application"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/httpx"
	"github.com/gin-gonic/gin"
)

type Module struct {
	handler *http.Handler
}

func New(dependencies application.Dependencies) *Module {
	return &Module{handler: http.NewHandler(application.NewService(dependencies))}
}

func (m *Module) RegisterRoutes(router gin.IRouter, guard httpx.Guard) {
	m.handler.RegisterRoutes(router, guard)
}
