package db

import (
	"context"
	"database/sql"
)

type stmtAdapter struct {
	stmt *sql.Stmt
}

func (s *stmtAdapter) ExecContext(ctx context.Context, args ...any) (Result, error) {
	return s.stmt.ExecContext(ctx, args...)
}

func (s *stmtAdapter) QueryContext(ctx context.Context, args ...any) (Rows, error) {
	return s.stmt.QueryContext(ctx, args...)
}

func (s *stmtAdapter) QueryRowContext(ctx context.Context, args ...any) Row {
	return s.stmt.QueryRowContext(ctx, args...)
}

func (s *stmtAdapter) Close() error {
	return s.stmt.Close()
}

func newSqlStmtAdapter(stmt *sql.Stmt) *stmtAdapter {
	return &stmtAdapter{stmt: stmt}
}
