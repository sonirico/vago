package postgres

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sonirico/vago/db"
)

func TestPgxRow_Err(t *testing.T) {
	t.Parallel()

	// Arrange: pgx.Row has no Err method, so pgxRow.Err has nothing to wrap
	// and always reports nil - documented on the method itself.
	row := &pgxRow{}

	// Act
	err := row.Err()

	// Assert
	assert.NoError(t, err)
}

type recordingQuerier struct {
	calls []recordedCall
}

type recordedCall struct {
	method string
	query  string
	args   []any
}

func (q *recordingQuerier) ExecContext(_ context.Context, query string, args ...any) (db.Result, error) {
	q.calls = append(q.calls, recordedCall{"ExecContext", query, args})
	return nil, nil
}

func (q *recordingQuerier) QueryContext(_ context.Context, query string, args ...any) (db.Rows, error) {
	q.calls = append(q.calls, recordedCall{"QueryContext", query, args})
	return nil, nil
}

func (q *recordingQuerier) QueryRowContext(_ context.Context, query string, args ...any) db.Row {
	q.calls = append(q.calls, recordedCall{"QueryRowContext", query, args})
	return nil
}

func (q *recordingQuerier) PrepareContext(context.Context, string) (db.Stmt, error) {
	return nil, nil
}

func TestPgxStmt(t *testing.T) {
	t.Parallel()

	const query = "SELECT $1"

	type testCase struct {
		name       string
		run        func(stmt db.Stmt) error
		wantMethod string
	}

	tests := []testCase{
		{
			name: "ExecContext",
			run: func(stmt db.Stmt) error {
				_, err := stmt.ExecContext(context.Background(), 1)
				return err
			},
			wantMethod: "ExecContext",
		},
		{
			name: "QueryContext",
			run: func(stmt db.Stmt) error {
				_, err := stmt.QueryContext(context.Background(), 1)
				return err
			},
			wantMethod: "QueryContext",
		},
		{
			name: "QueryRowContext",
			run: func(stmt db.Stmt) error {
				stmt.QueryRowContext(context.Background(), 1)
				return nil
			},
			wantMethod: "QueryRowContext",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name+" delegates the SQL text and args to the querier", func(t *testing.T) {
			t.Parallel()

			// Arrange
			querier := &recordingQuerier{}
			stmt := newPgxStmt(querier, query)

			// Act
			err := tc.run(stmt)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, []recordedCall{{tc.wantMethod, query, []any{1}}}, querier.calls)
		})
	}

	t.Run("Close is a no-op", func(t *testing.T) {
		t.Parallel()

		stmt := newPgxStmt(&recordingQuerier{}, query)

		assert.NoError(t, stmt.Close())
	})
}

func TestPgxPrepareContext(t *testing.T) {
	t.Parallel()

	t.Run("pool adapter returns a stmt without touching the pool", func(t *testing.T) {
		t.Parallel()

		stmt, err := newPgxAdapter(nil).PrepareContext(context.Background(), "SELECT 1")

		require.NoError(t, err)
		assert.NotNil(t, stmt)
	})

	t.Run("tx adapter returns a stmt without touching the tx", func(t *testing.T) {
		t.Parallel()

		stmt, err := (&pgxTxAdapter{}).PrepareContext(context.Background(), "SELECT 1")

		require.NoError(t, err)
		assert.NotNil(t, stmt)
	})
}
