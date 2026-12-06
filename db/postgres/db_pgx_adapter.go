package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sonirico/vago/db"
)

type pgxAdapter struct {
	db *pgxpool.Pool
}

func newPgxAdapter(db *pgxpool.Pool) *pgxAdapter {
	return &pgxAdapter{db: db}
}

func (p *pgxAdapter) ExecContext(ctx context.Context, query string, args ...any) (db.Result, error) {
	tag, err := p.db.Exec(ctx, query, args...)
	return &pgxResult{tag}, err
}

func (p *pgxAdapter) QueryContext(ctx context.Context, query string, args ...any) (db.Rows, error) {
	rows, err := p.db.Query(ctx, query, args...)
	return &pgxRows{rows}, err
}

func (p *pgxAdapter) QueryRowContext(ctx context.Context, query string, args ...any) db.Row {
	return &pgxRow{p.db.QueryRow(ctx, query, args...)}
}

func (p *pgxAdapter) PrepareContext(_ context.Context, query string) (db.Stmt, error) {
	return newPgxStmt(p, query), nil
}

func (p *pgxAdapter) Begin(ctx context.Context) (db.Tx, error) {
	tx, err := p.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return &pgxTxAdapter{tx}, nil
}

func (p *pgxAdapter) Close() error {
	p.db.Close()
	return nil
}

// pgxResult wraps pgx.CommandTag to implement Result interface
type pgxResult struct {
	tag pgconn.CommandTag
}

func (r *pgxResult) LastInsertId() (int64, error) {
	return 0, nil // pgx doesn't support LastInsertId
}

func (r *pgxResult) RowsAffected() (int64, error) {
	return r.tag.RowsAffected(), nil
}

// pgxRows wraps pgx.Rows to implement Rows interface
type pgxRows struct {
	rows pgx.Rows
}

func (r *pgxRows) Err() error {
	return r.rows.Err()
}

func (r *pgxRows) Next() bool {
	return r.rows.Next()
}

func (r *pgxRows) Scan(dest ...any) error {
	return r.rows.Scan(dest...)
}

func (r *pgxRows) Close() error {
	r.rows.Close()
	return nil
}

func (r *pgxRows) Columns() ([]string, error) {
	fields := r.rows.FieldDescriptions()
	columns := make([]string, len(fields))
	for i, field := range fields {
		columns[i] = string(field.Name)
	}
	return columns, nil
}

// pgxRow wraps pgx.Row to implement Row interface
type pgxRow struct {
	row pgx.Row
}

func (r *pgxRow) Scan(dest ...any) error {
	return r.row.Scan(dest...)
}

// Err always returns nil: pgx.Row has no Err method, so there is no
// pre-scan error to surface here. Unlike the database/sql-backed Row
// implementations in this package, whose Err() reports a real pre-scan
// failure, this implementation cannot detect one - use the error returned
// by Scan instead.
func (r *pgxRow) Err() error {
	return nil
}

// pgxTxAdapter implements Tx interface using pgx.Tx
type pgxTxAdapter struct {
	tx pgx.Tx
}

func (t *pgxTxAdapter) ExecContext(ctx context.Context, query string, args ...any) (db.Result, error) {
	tag, err := t.tx.Exec(ctx, query, args...)
	return &pgxResult{tag}, err
}

func (t *pgxTxAdapter) QueryContext(ctx context.Context, query string, args ...any) (db.Rows, error) {
	rows, err := t.tx.Query(ctx, query, args...)
	return &pgxRows{rows}, err
}

func (t *pgxTxAdapter) QueryRowContext(ctx context.Context, query string, args ...any) db.Row {
	return &pgxRow{t.tx.QueryRow(ctx, query, args...)}
}

func (t *pgxTxAdapter) PrepareContext(_ context.Context, query string) (db.Stmt, error) {
	return newPgxStmt(t, query), nil
}

func (t *pgxTxAdapter) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *pgxTxAdapter) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

// pgxStmt implements Stmt by holding the SQL text and delegating to its Querier on every call,
// leaving statement caching to pgx itself.
type pgxStmt struct {
	querier db.Querier
	query   string
}

func newPgxStmt(querier db.Querier, query string) *pgxStmt {
	return &pgxStmt{querier: querier, query: query}
}

func (s *pgxStmt) ExecContext(ctx context.Context, args ...any) (db.Result, error) {
	return s.querier.ExecContext(ctx, s.query, args...)
}

func (s *pgxStmt) QueryContext(ctx context.Context, args ...any) (db.Rows, error) {
	return s.querier.QueryContext(ctx, s.query, args...)
}

func (s *pgxStmt) QueryRowContext(ctx context.Context, args ...any) db.Row {
	return s.querier.QueryRowContext(ctx, s.query, args...)
}

func (s *pgxStmt) Close() error {
	return nil
}
