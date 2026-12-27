package logger

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
)

func New(cfg config.App, out io.Writer) (*slog.Logger, error) {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		return nil, fmt.Errorf("LOG_LEVEL: %w", err)
	}

	options := &slog.HandlerOptions{Level: level}
	if cfg.IsLocal() {
		return slog.New(slog.NewTextHandler(out, options)), nil
	}
	return slog.New(slog.NewJSONHandler(out, options)), nil
}
