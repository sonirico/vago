package streams

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

// testSliceStream is a ReadStream[string] over a fixed slice that surfaces
// a configurable terminal error once exhausted.
type testSliceStream struct {
	items []string
	err   error
	idx   int
	data  string
	done  bool
}

func newTestSliceStream(items []string, err error) *testSliceStream {
	return &testSliceStream{items: items, err: err}
}

func (s *testSliceStream) Next(_ context.Context) bool {
	if s.idx >= len(s.items) {
		s.done = true
		return false
	}
	s.data = s.items[s.idx]
	s.idx++
	return true
}

func (s *testSliceStream) Data() string { return s.data }

func (s *testSliceStream) Err() error {
	if s.done {
		return s.err
	}
	return nil
}

func TestPrepend(t *testing.T) {
	type testCase struct {
		name      string
		head      string
		tailItems []string
		tailErr   error
		wantItems []string
		wantErr   error
	}
	tests := []testCase{
		{
			name:      "head precedes tail items",
			head:      "head",
			tailItems: []string{"a", "b"},
			wantItems: []string{"head", "a", "b"},
		},
		{
			name:      "head only when tail is empty",
			head:      "head",
			wantItems: []string{"head"},
		},
		{
			name:      "tail error surfaces after items are consumed",
			head:      "head",
			tailItems: []string{"a"},
			tailErr:   errors.New("tail failed"),
			wantItems: []string{"head", "a"},
			wantErr:   errors.New("tail failed"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			s := Prepend(tc.head, newTestSliceStream(tc.tailItems, tc.tailErr))

			// Act
			items := Collect(t.Context(), s)

			// Assert
			require.Equal(t, tc.wantItems, items)
			if tc.wantErr == nil {
				require.NoError(t, s.Err())
			} else {
				require.EqualError(t, s.Err(), tc.wantErr.Error())
			}
		})
	}

	t.Run("Data returns the current item between Next calls", func(t *testing.T) {
		t.Parallel()
		// Arrange
		s := Prepend("head", newTestSliceStream([]string{"a"}, nil))

		// Act + Assert
		require.True(t, s.Next(t.Context()))
		require.Equal(t, "head", s.Data())
		require.Equal(t, "head", s.Data())
		require.True(t, s.Next(t.Context()))
		require.Equal(t, "a", s.Data())
	})

	t.Run("cancelled context stops the stream before the head", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		s := Prepend("head", newTestSliceStream([]string{"a"}, nil))

		// Act
		items := Collect(ctx, s)

		// Assert
		require.Empty(t, items)
		require.ErrorIs(t, s.Err(), context.Canceled)
	})

	t.Run("cancelled context stops the stream after the head", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		s := Prepend("head", newTestSliceStream([]string{"a"}, nil))

		// Act
		require.True(t, s.Next(ctx))
		cancel()

		// Assert
		require.False(t, s.Next(ctx))
		require.ErrorIs(t, s.Err(), context.Canceled)
	})

	t.Run("stream stays terminal after an error", func(t *testing.T) {
		t.Parallel()
		// Arrange - terminate the stream via a cancelled context
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		s := Prepend("head", newTestSliceStream([]string{"a"}, nil))
		require.False(t, s.Next(ctx))

		// Act + Assert - a fresh context does not revive the stream
		require.False(t, s.Next(t.Context()))
		require.ErrorIs(t, s.Err(), context.Canceled)
	})
}
