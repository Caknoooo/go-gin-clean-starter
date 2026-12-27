package main

import (
	"context"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/logger"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/postgres"
	"gorm.io/gorm"
)

type script func(ctx context.Context, db *gorm.DB) error

var scripts = map[string]script{
	"example_script": exampleScript,
}

func main() {
	if err := run(context.Background(), os.Args[1:]); err != nil {
		log.Fatalf("script: %v", err)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) != 1 || scripts[args[0]] == nil {
		return fmt.Errorf("usage: script <name>, available: %v", slices.Sorted(maps.Keys(scripts)))
	}

	cfg, err := config.Load()
	if err != nil {
		return err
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
	return scripts[args[0]](ctx, db)
}
