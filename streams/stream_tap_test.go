package streams

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// testTap wraps a stream in a Tap that records every observed item.
type testTap struct {
	stream   ReadStream[string]
	observed []string
}

func newTestTap(src ReadStream[string]) *testTap {
	tt := &testTap{}
	tt.stream = Tap(src, func(_ context.Context, item string) error {
		tt.observed = append(tt.observed, item)
		return nil
	})
	return tt
}

func TestTap(t *testing.T) {
	type testCase struct {
		name         string
		items        []string
		err          error
		wantItems    []string
		wantObserved []string
		wantErr      error
	}
	tests := []testCase{
		{
			name:         "observes every item in consumption order",
			items:        []string{"a", "b", "c"},
			wantItems:    []string{"a", "b", "c"},
			wantObserved: []string{"a", "b", "c"},
		},
		{
			name:  "never observes an empty stream",
			items: nil,
		},
		{
			name:         "does not observe the terminal error",
			items:        []string{"a"},
			err:          errors.New("boom"),
			wantItems:    []string{"a"},
			wantObserved: []string{"a"},
			wantErr:      errors.New("boom"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			tt := newTestTap(NewMemStream(tc.items...).FailWith(tc.err))

			// Act
			items := Collect(t.Context(), tt.stream)

			// Assert
			require.Equal(t, tc.wantItems, items)
			require.Equal(t, tc.wantObserved, tt.observed)
			if tc.wantErr == nil {
				require.NoError(t, tt.stream.Err())
			} else {
				require.EqualError(t, tt.stream.Err(), tc.wantErr.Error())
			}
		})
	}

	t.Run("Data is stable between Next calls", func(t *testing.T) {
		t.Parallel()
		// Arrange
		tt := newTestTap(NewMemStream("a", "b"))
		require.True(t, tt.stream.Next(t.Context()))

		// Act
		first, second := tt.stream.Data(), tt.stream.Data()

		// Assert
		require.Equal(t, "a", first)
		require.Equal(t, "a", second)
	})

	t.Run("Data advances after Next", func(t *testing.T) {
		t.Parallel()
		// Arrange
		tt := newTestTap(NewMemStream("a", "b"))
		require.True(t, tt.stream.Next(t.Context()))

		// Act
		require.True(t, tt.stream.Next(t.Context()))

		// Assert
		require.Equal(t, "b", tt.stream.Data())
	})

	t.Run("observe fires once per item regardless of Data calls", func(t *testing.T) {
		t.Parallel()
		// Arrange
		tt := newTestTap(NewMemStream("a", "b"))

		// Act - read each item twice
		var reads []string
		for tt.stream.Next(t.Context()) {
			reads = append(reads, tt.stream.Data(), tt.stream.Data())
		}

		// Assert
		require.Equal(t, []string{"a", "a", "b", "b"}, reads)
		require.Equal(t, []string{"a", "b"}, tt.observed)
	})

	t.Run("observe fires before the consumer reads the item", func(t *testing.T) {
		t.Parallel()
		// Arrange
		tt := newTestTap(NewMemStream("a"))

		// Act
		require.True(t, tt.stream.Next(t.Context()))

		// Assert - the observation already ran by the time Next returned
		require.Equal(t, []string{"a"}, tt.observed)
	})

	t.Run("does not observe when the source stops on a cancelled context", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		tt := newTestTap(NewMemStream("a"))

		// Act
		items := Collect(ctx, tt.stream)

		// Assert
		require.Empty(t, items)
		require.Empty(t, tt.observed)
		require.ErrorIs(t, tt.stream.Err(), context.Canceled)
	})

	t.Run("an observe error ends the stream at that item and is returned by Err", func(t *testing.T) {
		t.Parallel()
		// Arrange
		errObserve := errors.New("observe failed")
		src := NewMemStream("a", "bad", "c")
		stream := Tap(src, func(_ context.Context, item string) error {
			if item == "bad" {
				return errObserve
			}
			return nil
		})
		require.True(t, stream.Next(t.Context()))
		require.False(t, stream.Next(t.Context()))

		// Act
		next := stream.Next(t.Context())

		// Assert
		require.False(t, next)
		require.Equal(t, "bad", src.Data())
		require.ErrorIs(t, stream.Err(), errObserve)
	})

	t.Run("observe receives the ctx passed to Next", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx := context.WithValue(t.Context(), testCtxKey{}, "marker")
		var got any
		stream := Tap(NewMemStream("a"), func(ctx context.Context, _ string) error {
			got = ctx.Value(testCtxKey{})
			return nil
		})

		// Act
		require.True(t, stream.Next(ctx))

		// Assert
		require.Equal(t, "marker", got)
	})
}
