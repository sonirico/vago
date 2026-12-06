package db

import (
	"context"
	"database/sql"
)

type sqlAdapter struct {
	db *sql.DB
}

func (s *sqlAdapter) Close() error {
	return s.db.Close()
}

func (s *sqlAdapter) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	return s.db.ExecContext(ctx, query, args...)
}

func (s *sqlAdapter) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	return s.db.QueryContext(ctx, query, args...)
}

func (s *sqlAdapter) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	return s.db.QueryRowContext(ctx, query, args...)
}

func (s *sqlAdapter) PrepareContext(ctx context.Context, query string) (Stmt, error) {
	stmt, err := s.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}

	return newSqlStmtAdapter(stmt), nil
}

func (s *sqlAdapter) Begin(ctx context.Context) (Tx, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	return newSqlTxAdapter(tx), nil
}

func newSqlAdapter(db *sql.DB) *sqlAdapter {
	return &sqlAdapter{db: db}
}

// NewDatabaseSqlHandler adapts a *sql.DB into a Handler. Exported so backend
// adapters outside this package (e.g. db/clickhouse, which drives ClickHouse
// through database/sql) can build a Handler without duplicating this adapter.
func NewDatabaseSqlHandler(db *sql.DB) Handler {
	return newSqlAdapter(db)
}
