package streams

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCollect(t *testing.T) {
	type testCase struct {
		name      string
		items     []string
		err       error
		wantItems []string
		wantErr   error
	}
	tests := []testCase{
		{
			name:      "returns every item in consumption order",
			items:     []string{"a", "b", "c"},
			wantItems: []string{"a", "b", "c"},
		},
		{
			name:  "returns nil for an empty stream",
			items: nil,
		},
		{
			name:      "returns the items consumed before the terminal error",
			items:     []string{"a"},
			err:       errors.New("boom"),
			wantItems: []string{"a"},
			wantErr:   errors.New("boom"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			s := NewMemStream(tc.items...).FailWith(tc.err)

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

	t.Run("stops when the context is cancelled", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		s := NewMemStream("a")

		// Act
		items := Collect(ctx, s)

		// Assert
		require.Empty(t, items)
		require.ErrorIs(t, s.Err(), context.Canceled)
	})
}
