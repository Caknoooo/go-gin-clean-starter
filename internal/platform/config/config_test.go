package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func from(values map[string]string) (config.Config, error) {
	return config.FromEnv(func(key string) string { return values[key] })
}

func TestDefaultsAndOverrides(t *testing.T) {
	cfg, err := from(map[string]string{"JWT_ACCESS_TTL": "5m", "CORS_ALLOWED_ORIGINS": "https://a.test, https://b.test"})
	require.NoError(t, err)
	assert.Equal(t, "8888", cfg.HTTP.Port)
	assert.Equal(t, 5*time.Minute, cfg.JWT.AccessTTL)
	assert.Equal(t, []string{"https://a.test", "https://b.test"}, cfg.HTTP.AllowedOrigins)
}

func TestReportsEveryInvalidValue(t *testing.T) {
	_, err := from(map[string]string{"SMTP_PORT": "abc", "HTTP_READ_TIMEOUT": "-1s"})
	assert.ErrorContains(t, err, "SMTP_PORT")
	assert.ErrorContains(t, err, "HTTP_READ_TIMEOUT")
}

func TestJWTSecretRules(t *testing.T) {
	for name, tc := range map[string]struct {
		env, secret string
		valid       bool
	}{
		"missing":          {config.EnvLocal, "", false},
		"short local":      {config.EnvLocal, "short", true},
		"short production": {config.EnvProduction, "short", false},
		"long production":  {config.EnvProduction, strings.Repeat("s", 32), true},
	} {
		cfg, err := from(map[string]string{"APP_ENV": tc.env, "JWT_SECRET": tc.secret})
		require.NoError(t, err)
		assert.Equal(t, tc.valid, cfg.ValidateAPI() == nil, name)
	}
}

func TestDSNKeepsSpecialCharacters(t *testing.T) {
	const password = `p@ss w/rd:?#'%`
	cfg, err := from(map[string]string{"DB_PASS": password, "DB_NAME": "shop"})
	require.NoError(t, err)
	parsed, err := pgx.ParseConfig(cfg.Database.DSN())
	require.NoError(t, err)
	assert.Equal(t, password, parsed.Password)
	assert.Equal(t, "shop", parsed.Database)
}
