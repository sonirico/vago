package streams

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMemStream(t *testing.T) {
	type testCase struct {
		name      string
		items     []string
		err       error
		wantItems []string
		wantErr   error
	}
	tests := []testCase{
		{
			name:      "yields every item in order",
			items:     []string{"a", "b", "c"},
			wantItems: []string{"a", "b", "c"},
		},
		{
			name:  "yields nothing when empty",
			items: nil,
		},
		{
			name:      "surfaces the failure after yielding every item",
			items:     []string{"a"},
			err:       errors.New("boom"),
			wantItems: []string{"a"},
			wantErr:   errors.New("boom"),
		},
		{
			name:    "surfaces the failure of an empty stream",
			err:     errors.New("boom"),
			wantErr: errors.New("boom"),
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

	t.Run("reports no failure while still mid-sequence", func(t *testing.T) {
		t.Parallel()
		// Arrange
		s := NewMemStream("a", "b").FailWith(errors.New("boom"))

		// Act
		require.True(t, s.Next(t.Context()))

		// Assert
		require.NoError(t, s.Err())
	})

	t.Run("Data is stable between Next calls", func(t *testing.T) {
		t.Parallel()
		// Arrange
		s := NewMemStream("a", "b")
		require.True(t, s.Next(t.Context()))

		// Act
		first, second := s.Data(), s.Data()

		// Assert
		require.Equal(t, "a", first)
		require.Equal(t, "a", second)
	})

	t.Run("stops on a cancelled context", func(t *testing.T) {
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

	t.Run("stays terminal after a cancellation", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		s := NewMemStream("a")
		require.False(t, s.Next(ctx))

		// Act + Assert - a fresh context does not revive the stream
		require.False(t, s.Next(t.Context()))
		require.ErrorIs(t, s.Err(), context.Canceled)
	})

	t.Run("reports the cancellation over the configured failure", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		s := NewMemStream("a").FailWith(errors.New("boom"))

		// Act
		require.False(t, s.Next(ctx))

		// Assert
		require.ErrorIs(t, s.Err(), context.Canceled)
	})
}
