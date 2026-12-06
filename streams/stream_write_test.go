package streams

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

var errTestWrite = errors.New("write failed")

func TestWrite(t *testing.T) {
	type testCase struct {
		name      string
		items     []int
		failOn    int
		wantItems []int
		wantErr   error
	}
	tests := []testCase{
		{
			name:      "pushes every item through write",
			items:     []int{1, 2, 3},
			wantItems: []int{1, 2, 3},
		},
		{
			name:      "returns the error of write",
			items:     []int{1, 2},
			failOn:    2,
			wantItems: []int{1},
			wantErr:   errTestWrite,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			var got []int
			sink := Write(func(_ context.Context, item int) error {
				if item == tc.failOn {
					return errTestWrite
				}
				got = append(got, item)
				return nil
			})

			// Act
			var err error
			for _, item := range tc.items {
				if err = sink.Write(t.Context(), item); err != nil {
					break
				}
			}

			// Assert
			require.Equal(t, tc.wantItems, got)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}

	t.Run("hands write the context it is called with", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		sink := Write(func(ctx context.Context, _ int) error { return ctx.Err() })

		// Act
		err := sink.Write(ctx, 1)

		// Assert
		require.ErrorIs(t, err, context.Canceled)
	})
}
