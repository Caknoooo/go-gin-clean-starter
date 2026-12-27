package migrator

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	advisoryLockKey = 7203115940

	createHistoryTable = `CREATE TABLE IF NOT EXISTS migrations (
		id bigserial PRIMARY KEY,
		name varchar(255) NOT NULL UNIQUE,
		batch bigint NOT NULL,
		created_at timestamptz
	)`
)

var ErrNothingToRollback = errors.New("no migrations to rollback")

type Migrator struct {
	db         *sql.DB
	migrations []Migration
}

type Status struct {
	Name  string
	Batch int
	RanAt time.Time
}

func (s Status) Pending() bool {
	return s.Batch == 0
}

func New(db *sql.DB, migrations []Migration) *Migrator {
	return &Migrator{db: db, migrations: migrations}
}

func (m *Migrator) Up(ctx context.Context) ([]string, error) {
	var applied []string
	err := m.withLock(ctx, func(conn *sql.Conn) error {
		history, err := readHistory(ctx, conn)
		if err != nil {
			return err
		}

		batch := 1
		ran := make(map[string]bool, len(history))
		for _, record := range history {
			ran[record.Name] = true
			batch = max(batch, record.Batch+1)
		}

		for _, migration := range m.migrations {
			if ran[migration.Name] {
				continue
			}
			err := execute(ctx, conn, migration.Up,
				"INSERT INTO migrations (name, batch, created_at) VALUES ($1, $2, now())", migration.Name, batch)
			if err != nil {
				return fmt.Errorf("migrate %s: %w", migration.Name, err)
			}
			applied = append(applied, migration.Name)
		}
		return nil
	})
	return applied, err
}

func (m *Migrator) RollbackLast(ctx context.Context) ([]string, error) {
	return m.rollback(ctx, func(record Status, lastBatch int) bool { return record.Batch == lastBatch })
}

func (m *Migrator) RollbackBatch(ctx context.Context, batch int) ([]string, error) {
	return m.rollback(ctx, func(record Status, _ int) bool { return record.Batch == batch })
}

func (m *Migrator) RollbackAll(ctx context.Context) ([]string, error) {
	return m.rollback(ctx, func(Status, int) bool { return true })
}

func (m *Migrator) Status(ctx context.Context) ([]Status, error) {
	var statuses []Status
	err := m.withLock(ctx, func(conn *sql.Conn) error {
		history, err := readHistory(ctx, conn)
		if err != nil {
			return err
		}

		ran := make(map[string]bool, len(history))
		for _, record := range history {
			ran[record.Name] = true
		}
		statuses = history
		for _, migration := range m.migrations {
			if !ran[migration.Name] {
				statuses = append(statuses, Status{Name: migration.Name})
			}
		}
		return nil
	})
	return statuses, err
}

func (m *Migrator) rollback(ctx context.Context, selected func(record Status, lastBatch int) bool) ([]string, error) {
	var reverted []string
	err := m.withLock(ctx, func(conn *sql.Conn) error {
		history, err := readHistory(ctx, conn)
		if err != nil {
			return err
		}
		if len(history) == 0 {
			return ErrNothingToRollback
		}

		known := make(map[string]Migration, len(m.migrations))
		for _, migration := range m.migrations {
			known[migration.Name] = migration
		}

		lastBatch := history[len(history)-1].Batch
		for i := len(history) - 1; i >= 0; i-- {
			record := history[i]
			if !selected(record, lastBatch) {
				continue
			}
			migration, ok := known[record.Name]
			if !ok {
				return fmt.Errorf("rollback %s: migration file not found", record.Name)
			}
			if err := execute(ctx, conn, migration.Down, "DELETE FROM migrations WHERE name = $1", record.Name); err != nil {
				return fmt.Errorf("rollback %s: %w", record.Name, err)
			}
			reverted = append(reverted, record.Name)
		}
		if len(reverted) == 0 {
			return ErrNothingToRollback
		}
		return nil
	})
	return reverted, err
}

func (m *Migrator) withLock(ctx context.Context, work func(*sql.Conn) error) error {
	conn, err := m.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock($1)", int64(advisoryLockKey)); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	defer conn.ExecContext(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", int64(advisoryLockKey))

	if _, err := conn.ExecContext(ctx, createHistoryTable); err != nil {
		return fmt.Errorf("create migrations table: %w", err)
	}
	return work(conn)
}

func readHistory(ctx context.Context, conn *sql.Conn) ([]Status, error) {
	rows, err := conn.QueryContext(ctx, "SELECT name, batch, created_at FROM migrations ORDER BY batch, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []Status
	for rows.Next() {
		var record Status
		var ranAt sql.NullTime
		if err := rows.Scan(&record.Name, &record.Batch, &ranAt); err != nil {
			return nil, err
		}
		record.RanAt = ranAt.Time
		history = append(history, record)
	}
	return history, rows.Err()
}

func execute(ctx context.Context, conn *sql.Conn, script, historyQuery string, historyArgs ...any) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, script); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, historyQuery, historyArgs...); err != nil {
		return err
	}
	return tx.Commit()
}
