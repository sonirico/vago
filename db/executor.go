package db

import (
	"context"
	"database/sql"
	"fmt"

	"errors"
)

type (
	dbExecutor struct {
		db Handler
	}

	ExecutorRO interface {
		Do(ctx context.Context, fn func(ctx Context) error) error
	}

	ExecutorRW interface {
		ExecutorRO
		DoTx(ctx context.Context, fn func(ctx Context) error) error
	}

	Executor interface {
		ExecutorRW
	}
)

// NewExecutor creates a new Executor using the provided Handler.
func NewExecutor(db Handler) Executor {
	return newExecutor(db)
}

// NewDatabaseSqlExecutor creates a new Executor for a *sql.DB database.
func NewDatabaseSqlExecutor(db *sql.DB) Executor {
	return newDatabaseSqlExecutor(db)
}

func newDatabaseSqlExecutor(db *sql.DB) Executor {
	return newExecutor(NewDatabaseSqlHandler(db))
}

func newExecutor(db Handler) Executor {
	return &dbExecutor{
		db: db,
	}
}

func (ds dbExecutor) do(fn func(querier Querier) error) error {
	return fn(ds.db)
}

func (ds dbExecutor) doTx(
	ctx context.Context,
	fn func(querier Querier) error,
) error {
	tx, err := ds.db.Begin(ctx)

	if err != nil {
		return fmt.Errorf("%w: %w", ErrBeginTx, err)
	}

	if fnErr := fn(tx); fnErr != nil {
		if errors.Is(fnErr, context.Canceled) {
			ctx = context.Background()
		}

		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
			return errors.Join(fnErr, rollbackErr)
		}
		return fnErr
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%w: %w", ErrCommit, err)
	}

	return nil
}

// Do executes a db query
func (ds dbExecutor) Do(ctx context.Context, fn func(ctx Context) error) error {
	return ds.do(func(querier Querier) error {
		repoCtx := NewRepoContext(ctx, querier)
		if err := fn(repoCtx); err != nil {
			return err
		}

		repoCtx.ExecAfterCommit(repoCtx)

		return nil
	})
}

// DoTx Executes a db query using a transaction
func (ds dbExecutor) DoTx(ctx context.Context, fn func(ctx Context) error) error {
	var repoCtx *RepoContext

	if err := ds.doTx(ctx, func(querier Querier) error {
		repoCtx = NewRepoContext(ctx, querier)

		return fn(repoCtx)
	}); err != nil {
		return err
	}

	return ds.do(func(querier Querier) error {
		repoCtx.ExecAfterCommit(NewRepoContext(ctx, querier))
		return nil
	})
}
