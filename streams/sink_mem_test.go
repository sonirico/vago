package streams

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMemSink(t *testing.T) {
	t.Run("keeps every item in write order", func(t *testing.T) {
		t.Parallel()
		// Arrange
		s := NewMemSink[string]()

		// Act
		require.NoError(t, s.Write(t.Context(), "a"))
		require.NoError(t, s.Write(t.Context(), "b"))

		// Assert
		require.Equal(t, []string{"a", "b"}, s.Items())
	})

	t.Run("yields nothing when nothing is written", func(t *testing.T) {
		t.Parallel()
		// Arrange
		s := NewMemSink[string]()

		// Act
		items := s.Items()

		// Assert
		require.Nil(t, items)
	})

	t.Run("rejects every write once failing", func(t *testing.T) {
		t.Parallel()
		// Arrange
		wantErr := errors.New("sink gone")
		s := NewMemSink[string]().FailWith(wantErr)

		// Act
		err := s.Write(t.Context(), "a")

		// Assert
		require.ErrorIs(t, err, wantErr)
	})

	t.Run("keeps nothing a rejected write carried", func(t *testing.T) {
		t.Parallel()
		// Arrange
		s := NewMemSink[string]().FailWith(errors.New("sink gone"))

		// Act
		require.Error(t, s.Write(t.Context(), "a"))

		// Assert
		require.Empty(t, s.Items())
	})

	t.Run("serves as the destination of a relayed stream", func(t *testing.T) {
		t.Parallel()
		// Arrange
		src := NewMemStream("a", "b")
		dst := NewMemSink[string]()

		// Act
		for _, item := range Collect(t.Context(), src) {
			require.NoError(t, dst.Write(t.Context(), item))
		}

		// Assert
		require.Equal(t, []string{"a", "b"}, dst.Items())
	})
}

// ExampleNewMemSink demonstrates writing items to memory.
func ExampleNewMemSink() {
	// Create a memory writer for strings
	writer := NewMemSink[string]()

	// Write some items
	items := []string{"hello", "world", "from", "memory"}
	for _, item := range items {
		if err := writer.Write(context.Background(), item); err != nil {
			fmt.Println("Error:", err)
			return
		}
	}

	// Get all items
	result := writer.Items()

	fmt.Printf("Items written: %d\n", len(result))
	fmt.Printf("Items: %v\n", result)
	// Output:
	// Items written: 4
	// Items: [hello world from memory]
}
