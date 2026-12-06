package streams

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

var errTestRead = errors.New("read failed")

type fakeRead struct {
	items []int
	err   error
	calls int
}

func (f *fakeRead) next(_ context.Context) (int, error) {
	f.calls++
	if f.calls > len(f.items) {
		return 0, f.err
	}
	return f.items[f.calls-1], nil
}

func TestRead(t *testing.T) {
	type testCase struct {
		name      string
		items     []int
		cancelled bool
		wantItems []int
		wantErr   error
		wantCalls int
	}
	tests := []testCase{
		{
			name:      "yields what next returns until it fails",
			items:     []int{1, 2, 3},
			wantItems: []int{1, 2, 3},
			wantErr:   errTestRead,
			wantCalls: 4,
		},
		{
			name:      "ends with the error of next",
			wantErr:   errTestRead,
			wantCalls: 1,
		},
		{
			name:      "ends with the context error without calling next",
			items:     []int{1},
			cancelled: true,
			wantErr:   context.Canceled,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			f := &fakeRead{items: tc.items, err: errTestRead}
			stream := Read(f.next)
			ctx, cancel := context.WithCancel(t.Context())
			if tc.cancelled {
				cancel()
			}
			defer cancel()

			// Act
			items := Collect(ctx, stream)

			// Assert
			require.Equal(t, tc.wantItems, items)
			require.ErrorIs(t, stream.Err(), tc.wantErr)
			require.Equal(t, tc.wantCalls, f.calls)
		})
	}

	t.Run("io.EOF from next ends the stream without an error", func(t *testing.T) {
		t.Parallel()
		// Arrange
		f := &fakeRead{items: []int{1, 2}, err: fmt.Errorf("read: %w", io.EOF)}
		stream := Read(f.next)

		// Act
		items := Collect(t.Context(), stream)

		// Assert
		require.Equal(t, []int{1, 2}, items)
		require.NoError(t, stream.Err())
	})

	t.Run("io.EOF from next is the error of the stream with WithReadEOFError", func(t *testing.T) {
		t.Parallel()
		// Arrange
		f := &fakeRead{items: []int{1, 2}, err: io.EOF}
		stream := Read(f.next, WithReadEOFError())

		// Act
		items := Collect(t.Context(), stream)

		// Assert
		require.Equal(t, []int{1, 2}, items)
		require.ErrorIs(t, stream.Err(), io.EOF)
	})

	t.Run("a further Next after an error does not call next", func(t *testing.T) {
		t.Parallel()
		// Arrange
		f := &fakeRead{err: errTestRead}
		stream := Read(f.next)
		require.False(t, stream.Next(t.Context()))

		// Act
		next := stream.Next(t.Context())

		// Assert
		require.False(t, next)
		require.Equal(t, 1, f.calls)
	})

	t.Run("a stream stopped by the context stays stopped", func(t *testing.T) {
		t.Parallel()
		// Arrange
		f := &fakeRead{items: []int{1}, err: errTestRead}
		stream := Read(f.next)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		require.False(t, stream.Next(ctx))

		// Act
		next := stream.Next(t.Context())

		// Assert
		require.False(t, next)
		require.Zero(t, f.calls)
		require.ErrorIs(t, stream.Err(), context.Canceled)
	})
}
