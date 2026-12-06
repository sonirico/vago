package db

import (
	"context"
)

// Query runs fn through executor.Do and returns its value.
func Query[T any](ctx context.Context, executor ExecutorRO, fn func(Context) (T, error)) (T, error) {
	var data T

	err := executor.Do(ctx, func(tx Context) error {
		var errQuery error
		data, errQuery = fn(tx)
		return errQuery
	})

	return data, err
}

// QueryTx runs fn through executor.DoTx and returns its value.
//
// fn's error is propagated to the transaction machinery, so a failing fn always rolls back instead
// of committing. The executor's error is returned as is: DoTx joins fn's error with a failed
// rollback, and reports a failed commit even though fn itself reported no error.
func QueryTx[T any](
	ctx context.Context,
	executor ExecutorRW,
	fn func(Context) (T, error),
) (T, error) {
	var data T

	err := executor.DoTx(ctx, func(tx Context) error {
		var errQuery error
		data, errQuery = fn(tx)
		return errQuery
	})

	return data, err
}
