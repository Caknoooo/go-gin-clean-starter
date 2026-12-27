package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Caknoooo/go-gin-clean-starter/internal/app"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/logger"
	"github.com/common-nighthawk/go-figure"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("api: %v", err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logs, err := logger.New(cfg.App, os.Stdout)
	if err != nil {
		return err
	}
	if cfg.App.IsLocal() {
		figure.NewColorFigure("Caknoo", "", "green", true).Print()
	}
	return app.Run(ctx, cfg, logs)
}
