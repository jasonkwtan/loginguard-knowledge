package database

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var initialSchema string

// InitSchema creates missing tables on startup.
func InitSchema(ctx context.Context, pool *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		// Serialize initialization on this database across Go processes.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(1823391534, 1)`); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, initialSchema)
		return err
	})
}
