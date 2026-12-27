package app

import (
	"context"
	"errors"
	"log/slog"

	authpostgres "github.com/Caknoooo/go-gin-clean-starter/internal/modules/auth/adapter/postgres"
	userpostgres "github.com/Caknoooo/go-gin-clean-starter/internal/modules/user/adapter/postgres"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/httpx"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/mailer"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/postgres"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func PostgresStores(db *gorm.DB) Stores {
	return Stores{
		Users:      userpostgres.NewRepository(db),
		Sessions:   authpostgres.NewSessionRepository(db),
		Transactor: postgres.NewTransactor(db),
		Ready:      postgres.Ping(db),
	}
}

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) (err error) {
	if err := cfg.ValidateAPI(); err != nil {
		return err
	}
	if !cfg.App.IsLocal() {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := postgres.Open(cfg.Database, logger)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, postgres.Close(db)) }()

	mail := mailer.NewAsync(mailer.NewSMTP(cfg.SMTP), logger, mailer.DefaultAsyncOptions())
	defer func() {
		deadline, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		err = errors.Join(err, mail.Close(deadline))
	}()

	handler, err := NewHandler(cfg, logger, PostgresStores(db), mail)
	if err != nil {
		return err
	}
	return httpx.Serve(ctx, cfg.HTTP, handler, logger)
}
