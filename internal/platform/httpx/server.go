package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/gin-gonic/gin"
)

const readinessTimeout = 2 * time.Second

func NewRouter(cfg config.HTTP, logger *slog.Logger, ready func(context.Context) error) (*gin.Engine, error) {
	router := gin.New()
	if err := router.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, err
	}
	router.Use(RequestID(), AccessLog(logger), gin.Recovery(), CORS(cfg.AllowedOrigins))

	router.GET("/healthz", func(ctx *gin.Context) {
		OK(ctx, "alive", nil)
	})
	router.GET("/readyz", func(ctx *gin.Context) {
		probe, cancel := context.WithTimeout(ctx.Request.Context(), readinessTimeout)
		defer cancel()
		if err := ready(probe); err != nil {
			_ = ctx.Error(err)
			abort(ctx, http.StatusServiceUnavailable, "not ready", "dependency unavailable")
			return
		}
		OK(ctx, "ready", nil)
	})

	return router, nil
}

func Serve(ctx context.Context, cfg config.HTTP, handler http.Handler, logger *slog.Logger) error {
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	failed := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "address", server.Addr)
		failed <- server.ListenAndServe()
	}()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		logger.Info("http server shutting down")
	}

	deadline, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(deadline); err != nil {
		return err
	}
	if err := <-failed; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
