package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sonirico/vago/db"
)

// NewExecutorPgx creates a new db.Executor for a pgxpool.Pool database.
func NewExecutorPgx(pool *pgxpool.Pool) db.Executor {
	return db.NewExecutor(newPgxAdapter(pool))
}
