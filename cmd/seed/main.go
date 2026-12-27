package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/Caknoooo/go-gin-clean-starter/internal/app"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/logger"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/postgres"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatalf("seed: %v", err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.App.IsProduction() {
		return errors.New("refusing to create demo accounts in production")
	}
	logs, err := logger.New(cfg.App, os.Stderr)
	if err != nil {
		return err
	}
	db, err := postgres.Open(cfg.Database, logs)
	if err != nil {
		return err
	}
	defer postgres.Close(db)

	created, err := app.Seed(ctx, app.PostgresStores(db))
	if err != nil {
		return err
	}
	log.Printf("seeded %d user(s)", created)
	return nil
}
