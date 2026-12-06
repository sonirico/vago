package db

import (
	"context"
	"strings"
	"testing"
)

type mockTx struct{}

func (m mockTx) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	return mockResult{}, nil
}
func (m mockTx) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	return mockRows{}, nil
}
func (m mockTx) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	return mockRow{}
}
func (m mockTx) PrepareContext(ctx context.Context, query string) (Stmt, error) {
	return mockStmt{}, nil
}
func (mockTx) Commit(ctx context.Context) error   { return nil }
func (mockTx) Rollback(ctx context.Context) error { return nil }

func TestHandlerInterface(t *testing.T) {
	var _ Handler = (*mockHandler)(nil)
}

type mockHandler struct{}

// ExecContext implements Handler.
func (m *mockHandler) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	return mockResult{}, nil
}

// QueryContext implements Handler.
func (m *mockHandler) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	return mockRows{}, nil
}

// QueryRowContext implements Handler.
func (m *mockHandler) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	return mockRow{}
}

// PrepareContext implements Handler.
func (m *mockHandler) PrepareContext(ctx context.Context, query string) (Stmt, error) {
	return mockStmt{}, nil
}

func (mockHandler) Querier() Querier                      { return nil }
func (mockHandler) Begin(ctx context.Context) (Tx, error) { return mockTx{}, nil }
func (mockHandler) Close() error                          { return nil }

func TestResultInterface(t *testing.T) {
	var _ Result = (*mockResult)(nil)
}

type mockResult struct{}

func (mockResult) LastInsertId() (int64, error) { return 1, nil }
func (mockResult) RowsAffected() (int64, error) { return 2, nil }

func TestRowsInterface(t *testing.T) {
	var _ Rows = (*mockRows)(nil)
}

type mockRows struct{}

func (mockRows) Err() error                 { return nil }
func (mockRows) Next() bool                 { return false }
func (mockRows) Scan(dst ...any) error      { return nil }
func (mockRows) Close() error               { return nil }
func (mockRows) Columns() ([]string, error) { return []string{"a"}, nil }

func TestRowInterface(t *testing.T) {
	var _ Row = (*mockRow)(nil)
}

type mockRow struct{}

func (mockRow) Scan(...any) error { return nil }
func (mockRow) Err() error        { return nil }

func TestQuerierInterface(t *testing.T) {
	var _ Querier = (*mockQuerier)(nil)
}

type mockQuerier struct{}

func (mockQuerier) ExecContext(ctx context.Context, query string, args ...any) (Result, error) {
	return mockResult{}, nil
}
func (mockQuerier) QueryContext(ctx context.Context, query string, args ...any) (Rows, error) {
	return mockRows{}, nil
}
func (mockQuerier) QueryRowContext(ctx context.Context, query string, args ...any) Row {
	return mockRow{}
}
func (mockQuerier) PrepareContext(ctx context.Context, query string) (Stmt, error) {
	return mockStmt{}, nil
}

func TestStmtInterface(t *testing.T) {
	var _ Stmt = (*mockStmt)(nil)
}

type mockStmt struct{}

func (mockStmt) ExecContext(ctx context.Context, args ...any) (Result, error) {
	return mockResult{}, nil
}
func (mockStmt) QueryContext(ctx context.Context, args ...any) (Rows, error) {
	return mockRows{}, nil
}
func (mockStmt) QueryRowContext(ctx context.Context, args ...any) Row { return mockRow{} }
func (mockStmt) Close() error                                         { return nil }

type mockBulkable struct {
	PKVal         []string
	UniqueKeysVal []string
	IncludePKVal  bool
	ColsVal       []string
	RowVal        []any
}

func (m *mockBulkable) PK() []string {
	return m.PKVal
}

func (m *mockBulkable) UniqueKeys() []string {
	return m.UniqueKeysVal
}

func (m *mockBulkable) IncludePKOnUpsert() bool {
	return m.IncludePKVal
}

func (m *mockBulkable) Cols() []string {
	return m.ColsVal
}

func (m *mockBulkable) Row() []any {
	return m.RowVal
}

// normalizeSQL standardizes SQL strings by removing newlines, tabs, and redundant spaces.
func normalizeSQL(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\t", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.TrimSpace(s)
	out := make([]rune, 0, len(s))
	lastSpace := false
	for _, r := range s {
		if r == ' ' {
			if !lastSpace {
				out = append(out, r)
			}
			lastSpace = true
		} else {
			out = append(out, r)
			lastSpace = false
		}
	}
	return string(out)
}
