package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	EnvLocal      = "localhost"
	EnvProduction = "production"

	minProductionSecretLength = 32
)

type (
	Config struct {
		App      App
		HTTP     HTTP
		Database Database
		JWT      JWT
		SMTP     SMTP
	}

	App struct {
		Env      string
		LogLevel string
	}

	HTTP struct {
		Port            string
		AllowedOrigins  []string
		TrustedProxies  []string
		ReadTimeout     time.Duration
		WriteTimeout    time.Duration
		IdleTimeout     time.Duration
		ShutdownTimeout time.Duration
	}

	Database struct {
		Host            string
		Port            string
		User            string
		Password        string
		Name            string
		SSLMode         string
		MaxOpenConns    int
		MaxIdleConns    int
		ConnMaxLifetime time.Duration
	}

	JWT struct {
		Secret     string
		Issuer     string
		AccessTTL  time.Duration
		RefreshTTL time.Duration
	}

	SMTP struct {
		Host       string
		Port       int
		SenderName string
		Email      string
		Password   string
	}
)

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}
	return FromEnv(os.Getenv)
}

func FromEnv(getenv func(string) string) (Config, error) {
	env := &reader{getenv: getenv}

	cfg := Config{
		App: App{
			Env:      env.text("APP_ENV", EnvLocal),
			LogLevel: env.text("LOG_LEVEL", "info"),
		},
		HTTP: HTTP{
			Port:            env.text("GOLANG_PORT", "8888"),
			AllowedOrigins:  env.list("CORS_ALLOWED_ORIGINS", "*"),
			TrustedProxies:  env.list("HTTP_TRUSTED_PROXIES", ""),
			ReadTimeout:     env.duration("HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    env.duration("HTTP_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:     env.duration("HTTP_IDLE_TIMEOUT", time.Minute),
			ShutdownTimeout: env.duration("HTTP_SHUTDOWN_TIMEOUT", 20*time.Second),
		},
		Database: Database{
			Host:            env.text("DB_HOST", "localhost"),
			Port:            env.text("DB_PORT", "5432"),
			User:            env.text("DB_USER", "postgres"),
			Password:        env.text("DB_PASS", ""),
			Name:            env.text("DB_NAME", "postgres"),
			SSLMode:         env.text("DB_SSLMODE", "prefer"),
			MaxOpenConns:    env.number("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    env.number("DB_MAX_IDLE_CONNS", 25),
			ConnMaxLifetime: env.duration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		},
		JWT: JWT{
			Secret:     env.text("JWT_SECRET", ""),
			Issuer:     env.text("JWT_ISSUER", "Template"),
			AccessTTL:  env.duration("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTTL: env.duration("JWT_REFRESH_TTL", 7*24*time.Hour),
		},
		SMTP: SMTP{
			Host:       env.text("SMTP_HOST", ""),
			Port:       env.number("SMTP_PORT", 587),
			SenderName: env.text("SMTP_SENDER_NAME", ""),
			Email:      env.text("SMTP_AUTH_EMAIL", ""),
			Password:   env.text("SMTP_AUTH_PASSWORD", ""),
		},
	}

	return cfg, errors.Join(env.errs...)
}

func (c Config) ValidateAPI() error {
	if c.JWT.Secret == "" {
		return errors.New("JWT_SECRET is required")
	}
	if c.App.IsProduction() && len(c.JWT.Secret) < minProductionSecretLength {
		return fmt.Errorf("JWT_SECRET must be at least %d characters in production", minProductionSecretLength)
	}
	return nil
}

func (a App) IsProduction() bool {
	return a.Env == EnvProduction
}

func (a App) IsLocal() bool {
	return a.Env == EnvLocal
}

func (d Database) DSN() string {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.User, d.Password),
		Host:     net.JoinHostPort(d.Host, d.Port),
		Path:     "/" + d.Name,
		RawQuery: url.Values{"sslmode": {d.SSLMode}}.Encode(),
	}
	return dsn.String()
}

type reader struct {
	getenv func(string) string
	errs   []error
}

func (r *reader) text(key, fallback string) string {
	if value := r.getenv(key); value != "" {
		return value
	}
	return fallback
}

func (r *reader) list(key, fallback string) []string {
	var values []string
	for _, value := range strings.Split(r.text(key, fallback), ",") {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func (r *reader) number(key string, fallback int) int {
	raw := r.getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		r.errs = append(r.errs, fmt.Errorf("%s must be a positive number", key))
	}
	return value
}

func (r *reader) duration(key string, fallback time.Duration) time.Duration {
	raw := r.getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value <= 0 {
		r.errs = append(r.errs, fmt.Errorf("%s must be a positive duration such as 15m", key))
	}
	return value
}
