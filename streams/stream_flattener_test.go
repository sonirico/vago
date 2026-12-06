package streams

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlatten(t *testing.T) {
	t.Parallel()

	t.Run("yields every item in order and skips empty slices", func(t *testing.T) {
		t.Parallel()

		// Arrange
		s := Flatten[int](NewMemStream([]int{1, 2}, nil, []int{}, []int{3}))

		// Act
		got := Collect(context.Background(), s)

		// Assert
		assert.Equal(t, []int{1, 2, 3}, got)
		require.NoError(t, s.Err())
	})

	t.Run("surfaces the inner stream's error", func(t *testing.T) {
		t.Parallel()

		// Arrange
		errInner := errors.New("inner failed")
		s := Flatten[int](NewMemStream([]int{1}).FailWith(errInner))

		// Act
		got := Collect(context.Background(), s)

		// Assert
		assert.Equal(t, []int{1}, got)
		require.ErrorIs(t, s.Err(), errInner)
	})
}

// ExampleFlatten demonstrates flattening a stream of slices.
func ExampleFlatten() {
	// Create a stream from a slice of slices
	data := [][]int{{1, 2}, {3, 4, 5}, {6}, {7, 8, 9}}
	stream := NewMemStream(data...)

	// Flatten the slices
	flattened := Flatten(stream)

	// Collect the results
	result, _ := Consume(context.Background(), flattened)
	fmt.Println(result)
	// Output: [1 2 3 4 5 6 7 8 9]
}
