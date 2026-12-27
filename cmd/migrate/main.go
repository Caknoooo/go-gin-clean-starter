package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/logger"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/migrator"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/postgres"
	"github.com/Caknoooo/go-gin-clean-starter/migrations"
)

const (
	migrationsDir = "migrations"
	usage         = "usage: migrate up | down [batch] | reset | status | create <name>"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatalf("migrate: %v", err)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	if args[0] == "create" {
		if len(args) != 2 {
			return errors.New(usage)
		}
		return report("created")(migrator.Create(migrationsDir, args[1], time.Now()))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logs, err := logger.New(cfg.App, os.Stderr)
	if err != nil {
		return err
	}
	source, err := migrator.Load(migrations.Files)
	if err != nil {
		return err
	}
	db, err := postgres.Open(cfg.Database, logs)
	if err != nil {
		return err
	}
	defer postgres.Close(db)
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	runner := migrator.New(sqlDB, source)

	switch {
	case args[0] == "up" && len(args) == 1:
		return report("migrated")(runner.Up(ctx))
	case args[0] == "down" && len(args) == 1:
		return report("rolled back")(runner.RollbackLast(ctx))
	case args[0] == "down" && len(args) == 2:
		batch, err := strconv.Atoi(args[1])
		if err != nil || batch <= 0 {
			return fmt.Errorf("invalid batch %q", args[1])
		}
		return report("rolled back")(runner.RollbackBatch(ctx, batch))
	case args[0] == "reset" && len(args) == 1:
		return report("rolled back")(runner.RollbackAll(ctx))
	case args[0] == "status" && len(args) == 1:
		return printStatus(runner.Status(ctx))
	default:
		return errors.New(usage)
	}
}

func report(action string) func([]string, error) error {
	return func(names []string, err error) error {
		for _, name := range names {
			fmt.Printf("%s %s\n", action, name)
		}
		if err == nil && len(names) == 0 {
			fmt.Println("nothing to do")
		}
		return err
	}
}

func printStatus(statuses []migrator.Status, err error) error {
	if err != nil {
		return err
	}
	fmt.Printf("%-60s %-8s %s\n%s\n", "Migration", "Batch", "Ran At", strings.Repeat("-", 90))
	for _, status := range statuses {
		if status.Pending() {
			fmt.Printf("%-60s %-8s %s\n", status.Name, "-", "pending")
			continue
		}
		fmt.Printf("%-60s %-8d %s\n", status.Name, status.Batch, status.RanAt.Format(time.DateTime))
	}
	return nil
}
