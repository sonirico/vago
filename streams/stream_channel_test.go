package streams

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChannel(t *testing.T) {
	t.Parallel()

	t.Run("yields the sent items in order and exhausts cleanly once closed", func(t *testing.T) {
		t.Parallel()

		// Arrange
		ch := make(chan string, 3)
		ch <- "a"
		ch <- "b"
		close(ch)
		s := Channel(ch)

		// Act
		got := Collect(context.Background(), s)

		// Assert
		assert.Equal(t, []string{"a", "b"}, got)
		require.NoError(t, s.Err())
	})

	t.Run("fails with the context error when cancelled while waiting", func(t *testing.T) {
		t.Parallel()

		// Arrange
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		s := Channel(make(chan string))

		// Act
		got := Collect(ctx, s)

		// Assert
		assert.Empty(t, got)
		require.ErrorIs(t, s.Err(), context.Canceled)
	})

	t.Run("stays exhausted after a cancellation even once items arrive", func(t *testing.T) {
		t.Parallel()

		// Arrange
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		ch := make(chan string, 1)
		s := Channel(ch)
		require.False(t, s.Next(ctx))
		ch <- "a"

		// Act
		next := s.Next(context.Background())

		// Assert
		assert.False(t, next)
		require.ErrorIs(t, s.Err(), context.Canceled)
	})
}

// ExampleChannel demonstrates reading values from a channel.
func ExampleChannel() {
	// Create a channel and send data to it
	ch := make(chan int, 3)
	ch <- 10
	ch <- 20
	ch <- 30
	close(ch)

	// Create a stream from the channel
	stream := Channel[int](ch)

	// Process all values from the channel
	for stream.Next(context.Background()) {
		fmt.Println(stream.Data())
	}
	// Output:
	// 10
	// 20
	// 30
}
