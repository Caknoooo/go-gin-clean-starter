package testkit

import (
	"context"
	"io"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/config"
	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/postgres"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

const DatabaseURLVariable = "TEST_DATABASE_URL"

func Logger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func EmptyPostgres(t *testing.T) *gorm.DB {
	t.Helper()
	raw := os.Getenv(DatabaseURLVariable)
	if raw == "" {
		t.Skipf("%s is not set", DatabaseURLVariable)
	}
	dsn, err := url.Parse(raw)
	require.NoError(t, err)

	pool := config.Database{MaxOpenConns: 5, MaxIdleConns: 2, ConnMaxLifetime: time.Minute}
	owner, err := postgres.OpenDSN(raw, pool, Logger())
	require.NoError(t, err)

	schema := "test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	require.NoError(t, owner.Exec("CREATE SCHEMA "+schema).Error)

	query := dsn.Query()
	query.Set("search_path", schema)
	dsn.RawQuery = query.Encode()
	db, err := postgres.OpenDSN(dsn.String(), pool, Logger())
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, postgres.Close(db))
		require.NoError(t, owner.WithContext(context.Background()).Exec("DROP SCHEMA "+schema+" CASCADE").Error)
		require.NoError(t, postgres.Close(owner))
	})
	return db
}
