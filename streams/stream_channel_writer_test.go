package streams

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChannelWriter(t *testing.T) {
	t.Parallel()

	t.Run("sends the items in write order", func(t *testing.T) {
		t.Parallel()

		// Arrange
		ch := make(chan int, 2)
		w := ChannelWriter(ch)

		// Act
		require.NoError(t, w.Write(t.Context(), 1))
		require.NoError(t, w.Write(t.Context(), 2))

		// Assert
		assert.Equal(t, 1, <-ch)
		assert.Equal(t, 2, <-ch)
	})

	t.Run("fails with the context's error when ctx is cancelled and nobody reads", func(t *testing.T) {
		t.Parallel()

		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		w := ChannelWriter(make(chan int))

		// Act
		err := w.Write(ctx, 1)

		// Assert
		require.ErrorIs(t, err, context.Canceled)
	})
}
