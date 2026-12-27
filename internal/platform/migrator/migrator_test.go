package migrator_test

import (
	"os"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Caknoooo/go-gin-clean-starter/internal/platform/migrator"
	"github.com/Caknoooo/go-gin-clean-starter/internal/testkit"
	"github.com/Caknoooo/go-gin-clean-starter/migrations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	one    = migrator.Migration{Name: "1_one", Up: "CREATE TABLE one (id int); CREATE TABLE one_more (id int);", Down: "DROP TABLE one; DROP TABLE one_more;"}
	two    = migrator.Migration{Name: "2_two", Up: "CREATE TABLE two (id int)", Down: "DROP TABLE two"}
	three  = migrator.Migration{Name: "3_three", Up: "CREATE TABLE three (id int)", Down: "DROP TABLE three"}
	broken = migrator.Migration{Name: "4_broken", Up: "CREATE TABLE partial (id int); SELECT missing;", Down: "SELECT 1"}
)

func TestLoadSortsAndRequiresPairs(t *testing.T) {
	file := &fstest.MapFile{Data: []byte("SELECT 1")}
	loaded, err := migrator.Load(fstest.MapFS{"2_b.up.sql": file, "2_b.down.sql": file, "1_a.up.sql": file, "1_a.down.sql": file})
	require.NoError(t, err)
	require.Len(t, loaded, 2)
	assert.Equal(t, "1_a", loaded[0].Name)

	_, err = migrator.Load(fstest.MapFS{"1_a.up.sql": file})
	assert.Error(t, err)
	_, err = migrator.Load(fstest.MapFS{"1_a.up.sql": file, "2_b.down.sql": file})
	assert.Error(t, err)

	_, err = migrator.Load(migrations.Files)
	assert.NoError(t, err)
}

func TestCreateWritesLoadablePair(t *testing.T) {
	dir := t.TempDir()
	paths, err := migrator.Create(dir, "Create Posts Table", time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC))
	require.NoError(t, err)
	assert.Len(t, paths, 2)

	loaded, err := migrator.Load(os.DirFS(dir))
	require.NoError(t, err)
	require.Len(t, loaded, 1)
	assert.Equal(t, "20300102030405_create_posts_table", loaded[0].Name)
	assert.Contains(t, loaded[0].Up, "CREATE TABLE posts")

	_, err = migrator.Create(dir, "../escape", time.Now())
	assert.Error(t, err)
}

func TestBatches(t *testing.T) {
	db, err := testkit.EmptyPostgres(t).DB()
	require.NoError(t, err)
	ctx := t.Context()
	names := func(result []string, err error) []string {
		t.Helper()
		require.NoError(t, err)
		return result
	}

	assert.Equal(t, []string{"1_one", "2_two"}, names(migrator.New(db, []migrator.Migration{one, two}).Up(ctx)))
	all := migrator.New(db, []migrator.Migration{one, two, three})
	statuses, err := all.Status(ctx)
	require.NoError(t, err)
	require.Len(t, statuses, 3)
	assert.True(t, statuses[2].Pending())

	assert.Equal(t, []string{"3_three"}, names(all.Up(ctx)))
	assert.Empty(t, names(all.Up(ctx)))
	assert.Equal(t, []string{"3_three"}, names(all.RollbackLast(ctx)))
	assert.Equal(t, []string{"3_three"}, names(all.Up(ctx)))
	assert.Equal(t, []string{"2_two", "1_one"}, names(all.RollbackBatch(ctx, 1)))
	assert.Equal(t, []string{"3_three"}, names(all.RollbackAll(ctx)))

	_, err = all.RollbackLast(ctx)
	assert.ErrorIs(t, err, migrator.ErrNothingToRollback)
}

func TestFailedMigrationLeavesNothingBehind(t *testing.T) {
	db, err := testkit.EmptyPostgres(t).DB()
	require.NoError(t, err)

	applied, err := migrator.New(db, []migrator.Migration{one, broken}).Up(t.Context())
	assert.ErrorContains(t, err, "4_broken")
	assert.Equal(t, []string{"1_one"}, applied)

	var exists bool
	require.NoError(t, db.QueryRow("SELECT to_regclass('partial') IS NOT NULL").Scan(&exists))
	assert.False(t, exists)
}

func TestConcurrentRunsApplyOnce(t *testing.T) {
	db, err := testkit.EmptyPostgres(t).DB()
	require.NoError(t, err)

	var group sync.WaitGroup
	results := make([][]string, 4)
	failures := make([]error, 4)
	for i := range results {
		group.Add(1)
		go func() {
			defer group.Done()
			results[i], failures[i] = migrator.New(db, []migrator.Migration{one, two}).Up(t.Context())
		}()
	}
	group.Wait()

	total := 0
	for i := range results {
		assert.NoError(t, failures[i])
		total += len(results[i])
	}
	assert.Equal(t, 2, total)
}
