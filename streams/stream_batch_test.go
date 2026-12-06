package streams

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

var errTestBatch = errors.New("src failed")

func TestBatch(t *testing.T) {
	type testCase struct {
		name      string
		n         int
		input     [][]int
		err       error
		wantItems [][]int
		wantErr   error
	}
	tests := []testCase{
		{
			name:      "yields once the accumulated items reach n",
			n:         3,
			input:     [][]int{{1}, {2}, {3}, {4}, {5}, {6}},
			wantItems: [][]int{{1, 2, 3}, {4, 5, 6}},
		},
		{
			name:      "never splits an input slice",
			n:         3,
			input:     [][]int{{1, 2}, {3, 4, 5}},
			wantItems: [][]int{{1, 2, 3, 4, 5}},
		},
		{
			name:      "yields an input slice larger than n whole",
			n:         2,
			input:     [][]int{{1, 2, 3}},
			wantItems: [][]int{{1, 2, 3}},
		},
		{
			name:      "an empty slice flushes what is accumulated",
			n:         10,
			input:     [][]int{{1}, {2}, nil, {3}},
			wantItems: [][]int{{1, 2}, {3}},
		},
		{
			name:      "an empty slice with nothing accumulated yields nothing and keeps reading",
			n:         2,
			input:     [][]int{nil, {}, {1, 2}, nil, nil},
			wantItems: [][]int{{1, 2}},
		},
		{
			name:      "yields the remainder when src ends",
			n:         10,
			input:     [][]int{{1}, {2}},
			wantItems: [][]int{{1, 2}},
		},
		{
			name:      "yields the remainder before ending with the error of src",
			n:         10,
			input:     [][]int{{1}, {2}},
			err:       errTestBatch,
			wantItems: [][]int{{1, 2}},
			wantErr:   errTestBatch,
		},
		{
			name:    "ends with the error of src when nothing is accumulated",
			n:       10,
			input:   [][]int{nil},
			err:     errTestBatch,
			wantErr: errTestBatch,
		},
		{
			name:      "n below 1 yields every non-empty slice as is",
			n:         0,
			input:     [][]int{{1}, nil, {2, 3}},
			wantItems: [][]int{{1}, {2, 3}},
		},
		{
			name:      "a negative n yields every non-empty slice as is",
			n:         -4,
			input:     [][]int{{1}, {2, 3}},
			wantItems: [][]int{{1}, {2, 3}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			stream := Batch(NewMemStream(tc.input...).FailWith(tc.err), tc.n)

			// Act
			items := Collect(t.Context(), stream)

			// Assert
			require.Equal(t, tc.wantItems, items)
			require.ErrorIs(t, stream.Err(), tc.wantErr)
		})
	}

	t.Run("ends with the context error when cancelled before any item", func(t *testing.T) {
		t.Parallel()
		// Arrange
		stream := Batch(NewMemStream([]int{1}, []int{2}), 10)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		// Act
		items := Collect(ctx, stream)

		// Assert
		require.Empty(t, items)
		require.ErrorIs(t, stream.Err(), context.Canceled)
	})

	t.Run("a further Next after the end returns false", func(t *testing.T) {
		t.Parallel()
		// Arrange
		stream := Batch(NewMemStream([]int{1}), 10)
		require.Equal(t, [][]int{{1}}, Collect(t.Context(), stream))

		// Act
		next := stream.Next(t.Context())

		// Assert
		require.False(t, next)
	})
}
