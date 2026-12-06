package db

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"errors"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type test struct {
	prepare     func() *sql.DB
	description string
	input       func(ctx Context) error
	want        error
}

var (
	ErrTest = errors.New("test error")
)

func TestExecutorDo(t *testing.T) {

	tests := []test{
		{
			description: "Should work correctly",
			prepare: func() *sql.DB {
				db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))

				if err != nil {
					t.Fatalf(
						"an error '%s' was not expected when opening a stub database connection",
						err,
					)
				}

				users := sqlmock.NewRows([]string{"id", "title"}).
					AddRow(1, "one")

				mock.ExpectQuery("SELECT * FROM users WHERE id = $1;").
					WithArgs(1).
					WillReturnRows(users)

				return db
			},
			input: func(ctx Context) error {
				type row struct {
					Id    string
					Title string
				}

				var tmp row

				var id = 1

				statement := `SELECT * FROM users WHERE id = $1;`

				if err := ctx.Querier().QueryRowContext(
					ctx,
					statement,
					id,
				).Scan(
					&tmp.Id,
					&tmp.Title,
				); err != nil {
					return err
				}

				return nil
			},
			want: nil,
		},
		{
			description: "Should fail",
			prepare: func() *sql.DB {
				db, _, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))

				if err != nil {
					t.Fatalf(
						"an error '%s' was not expected when opening a stub database connection",
						err,
					)
				}

				return db
			},
			input: func(ctx Context) error {
				return ErrTest
			},
			want: ErrTest,
		},
	}

	for _, testcase := range tests {
		db := testcase.prepare()

		defer db.Close()

		ex := newDatabaseSqlExecutor(db)

		err := ex.Do(context.Background(), testcase.input)

		if !errors.Is(err, testcase.want) {
			t.Errorf("Expected: %v, got: %v", testcase.want, err)
		}

	}
}

func TestExecutorDoTx(t *testing.T) {

	tests := []test{
		{
			description: "Should work correctly",
			prepare: func() *sql.DB {
				db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))

				if err != nil {
					t.Fatalf(
						"an error '%s' was not expected when opening a stub database connection",
						err,
					)
				}

				users := sqlmock.NewRows([]string{"id", "title"}).
					AddRow(1, "one")

				mock.ExpectBegin()

				mock.ExpectQuery("SELECT * FROM users WHERE id = $1;").
					WithArgs(1).
					WillReturnRows(users)

				mock.ExpectCommit()

				return db
			},
			input: func(ctx Context) error {
				type row struct {
					Id    string
					Title string
				}

				var tmp row

				var id = 1

				statement := `SELECT * FROM users WHERE id = $1;`

				if err := ctx.Querier().QueryRowContext(
					ctx,
					statement,
					id,
				).Scan(
					&tmp.Id,
					&tmp.Title,
				); err != nil {
					return err
				}

				return nil
			},
			want: nil,
		},
		{
			description: "Should fail",
			prepare: func() *sql.DB {
				db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))

				if err != nil {
					t.Fatalf(
						"an error '%s' was not expected when opening a stub database connection",
						err,
					)
				}

				mock.ExpectBegin()
				mock.ExpectRollback()

				return db
			},
			input: func(ctx Context) error {
				return ErrTest
			},
			want: ErrTest,
		},
	}

	for _, testcase := range tests {
		db := testcase.prepare()

		defer db.Close()

		ex := newDatabaseSqlExecutor(db)

		err := ex.DoTx(context.Background(), testcase.input)

		if !errors.Is(err, testcase.want) {
			t.Errorf("Expected: %v, got: %v", testcase.want, err)
		}

	}
}

// Example for Do and DoTx usage with a database service and context.
func ExampleExecutor() {
	db, mock, _ := sqlmock.New(
		sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	defer db.Close()

	// Setup mock expectations
	mock.ExpectQuery("SELECT 1;").
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))

	ex := newDatabaseSqlExecutor(db)

	err := ex.Do(context.Background(), func(ctx Context) error {
		var n int
		return ctx.Querier().
			QueryRowContext(ctx, "SELECT 1;").Scan(&n)
	})
	fmt.Println("Do error:", err)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT 2;").
		WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(2))
	mock.ExpectCommit()

	err = ex.DoTx(context.Background(), func(ctx Context) error {
		var n int
		return ctx.Querier().QueryRowContext(ctx, "SELECT 2;").Scan(&n)
	})
	fmt.Println("DoTx error:", err)

	// Output:
	// Do error: <nil>
	// DoTx error: <nil>
}

type executorDoTxFixture struct {
	executor Executor
	mock     sqlmock.Sqlmock
}

func newTestExecutorDoTxFixture(t *testing.T) executorDoTxFixture {
	t.Helper()

	conn, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, conn.Close())
	})

	return executorDoTxFixture{
		executor: newDatabaseSqlExecutor(conn),
		mock:     mock,
	}
}

func TestExecutorDoTxErrors(t *testing.T) {
	errBegin := errors.New("begin failed")
	errCommit := errors.New("commit failed")
	errRollback := errors.New("rollback failed")

	type testCase struct {
		name       string
		setup      func(mock sqlmock.Sqlmock)
		fnErr      error
		wantFnRuns bool
		wantErrs   []error
		wantNotErr []error
	}

	tests := []testCase{
		{
			name: "joins fn's error with the rollback error",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectRollback().WillReturnError(errRollback)
			},
			fnErr:      ErrTest,
			wantFnRuns: true,
			wantErrs:   []error{ErrTest, errRollback},
			wantNotErr: []error{ErrBeginTx, ErrCommit},
		},
		{
			name: "returns fn's error alone when the rollback succeeds",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectRollback()
			},
			fnErr:      ErrTest,
			wantFnRuns: true,
			wantErrs:   []error{ErrTest},
			wantNotErr: []error{errRollback, ErrBeginTx, ErrCommit},
		},
		{
			name: "wraps a begin failure in ErrBeginTx without running fn",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(errBegin)
			},
			wantFnRuns: false,
			wantErrs:   []error{ErrBeginTx, errBegin},
			wantNotErr: []error{ErrCommit},
		},
		{
			name: "wraps a commit failure in ErrCommit",
			setup: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectCommit().WillReturnError(errCommit)
			},
			wantFnRuns: true,
			wantErrs:   []error{ErrCommit, errCommit},
			wantNotErr: []error{ErrBeginTx},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			fx := newTestExecutorDoTxFixture(t)
			tc.setup(fx.mock)
			fnRan := false

			// Act
			err := fx.executor.DoTx(context.Background(), func(Context) error {
				fnRan = true
				return tc.fnErr
			})

			// Assert
			require.Error(t, err)
			for _, want := range tc.wantErrs {
				assert.ErrorIs(t, err, want)
			}
			for _, notWant := range tc.wantNotErr {
				assert.NotErrorIs(t, err, notWant)
			}
			assert.Equal(t, tc.wantFnRuns, fnRan)
			assert.NoError(t, fx.mock.ExpectationsWereMet())
		})
	}
}

// TestExecutorDoTxBeginsWithContext is the regression test for Begin ignoring its ctx: a
// cancelled ctx must fail the begin with context.Canceled, which only happens when the ctx
// reaches sql.DB.BeginTx. A Begin without ctx would start the expected tx and run fn.
func TestExecutorDoTxBeginsWithContext(t *testing.T) {
	t.Parallel()

	// Arrange
	fx := newTestExecutorDoTxFixture(t)
	fx.mock.MatchExpectationsInOrder(false)
	fx.mock.ExpectBegin()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fnRan := false

	// Act
	err := fx.executor.DoTx(ctx, func(Context) error {
		fnRan = true
		return nil
	})

	// Assert
	require.ErrorIs(t, err, ErrBeginTx)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, fnRan)
}
