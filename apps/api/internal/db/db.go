package db

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/zone"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	// Simple protocol lets a migration file contain multiple statements and
	// keeps pgx from holding prepared statements across RLS settings.
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	// Statements are recorded without their parameters, which carry client data.
	cfg.ConnConfig.Tracer = otelpgx.NewTracer()
	// CURRENT_DATE, ::date and date_trunc follow the session zone, so it is the
	// service's zone and not the server's setting.
	cfg.ConnConfig.RuntimeParams["timezone"] = zone.Name()
	// A time.Time argument keeps its local day in a DATE column.
	cfg.AfterConnect = registerLocalTimeArguments
	cfg.MaxConns = 12
	cfg.MinConns = 1
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

func Migrate(ctx context.Context, pool *pgxpool.Pool) error { return migrateBefore(ctx, pool, "") }

// migrateBefore applies the pending migrations whose names sort before stop,
// or all of them when stop is empty.
func migrateBefore(ctx context.Context, pool *pgxpool.Pool, stop string) error {
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`); err != nil {
		return err
	}

	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		if stop != "" && name >= stop {
			break
		}
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, name).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		body, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		if err := applyMigration(ctx, pool, name, string(body)); err != nil {
			return err
		}
	}
	return nil
}

// applyMigration runs one migration and records it in one transaction, which
// names itself in the change history as the job "Migration".
func applyMigration(ctx context.Context, pool *pgxpool.Pool, name, body string) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := WithActor(ctx, tx, Actor{Channel: "system", Job: "Migration"}); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, body); err != nil {
			return fmt.Errorf("apply %s: %w", name, err)
		}
		_, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES($1) ON CONFLICT DO NOTHING`, name)
		return err
	})
}

// SetRolePassword replaces a login role's password. ALTER ROLE takes no bind
// parameters, so the statement is composed server-side with format(), which
// quotes the identifier and the literal.
func SetRolePassword(ctx context.Context, pool *pgxpool.Pool, role, password string) error {
	var stmt string
	if err := pool.QueryRow(ctx, `SELECT format('ALTER ROLE %I PASSWORD %L', $1::text, $2::text)`, role, password).Scan(&stmt); err != nil {
		return fmt.Errorf("compose password statement: %w", err)
	}
	if _, err := pool.Exec(ctx, stmt); err != nil {
		return fmt.Errorf("set password of role %s: %w", role, err)
	}
	return nil
}

// IsUniqueViolation reports whether err is a unique constraint violation.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
