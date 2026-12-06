package db

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

var _ ExecutorRWO = NoopExecutor{}

func TestNoopExecutor(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name string
		run  func(ex NoopExecutor, fn func(ctx Context) error) error
	}

	tests := []testCase{
		{
			name: "Do",
			run: func(ex NoopExecutor, fn func(ctx Context) error) error {
				return ex.Do(context.Background(), fn)
			},
		},
		{
			name: "DoTx",
			run: func(ex NoopExecutor, fn func(ctx Context) error) error {
				return ex.DoTx(context.Background(), fn)
			},
		},
		{
			name: "DoRead",
			run: func(ex NoopExecutor, fn func(ctx Context) error) error {
				return ex.DoRead(context.Background(), fn)
			},
		},
		{
			name: "DoWrite",
			run: func(ex NoopExecutor, fn func(ctx Context) error) error {
				return ex.DoWrite(context.Background(), fn)
			},
		},
		{
			name: "RO().Do",
			run: func(ex NoopExecutor, fn func(ctx Context) error) error {
				return ex.RO().Do(context.Background(), fn)
			},
		},
		{
			name: "RW().DoTx",
			run: func(ex NoopExecutor, fn func(ctx Context) error) error {
				return ex.RW().DoTx(context.Background(), fn)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name+" returns ErrNoopExecutor without calling fn", func(t *testing.T) {
			t.Parallel()

			// Arrange
			ex := NewNoopExecutor()
			called := false
			fn := func(Context) error {
				called = true
				return nil
			}

			// Act
			err := tc.run(ex, fn)

			// Assert
			require.ErrorIs(t, err, ErrNoopExecutor)
			require.False(t, called)
		})
	}
}
