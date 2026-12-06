package streams

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

type iter2Item struct {
	value int
	err   error
}

func TestIter(t *testing.T) {
	t.Run("yields every item", func(t *testing.T) {
		// Arrange
		stream := NewMemStream(1, 2, 3)

		// Act
		var got []int
		for v := range Iter(context.Background(), stream) {
			got = append(got, v)
		}

		// Assert
		assert.Equal(t, []int{1, 2, 3}, got)
		assert.NoError(t, stream.Err())
	})

	t.Run("stops when the consumer breaks", func(t *testing.T) {
		// Arrange
		stream := NewMemStream(1, 2, 3)

		// Act
		var got []int
		for v := range Iter(context.Background(), stream) {
			got = append(got, v)
			break
		}

		// Assert
		assert.Equal(t, []int{1}, got)
		assert.True(t, stream.Next(context.Background()), "stream should not be drained")
	})
}

func TestIter2(t *testing.T) {
	srcErr := errors.New("source failed")

	tests := []struct {
		name     string
		stream   ReadStream[int]
		expected []iter2Item
	}{
		{
			name:     "clean exhaustion yields no error",
			stream:   NewMemStream(1, 2),
			expected: []iter2Item{{1, nil}, {2, nil}},
		},
		{
			name:     "terminal error is yielded once at the end",
			stream:   NewMemStream(1, 2).FailWith(srcErr),
			expected: []iter2Item{{1, nil}, {2, nil}, {0, srcErr}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			var got []iter2Item
			for v, err := range Iter2(context.Background(), tt.stream) {
				got = append(got, iter2Item{v, err})
			}

			// Assert
			assert.Equal(t, tt.expected, got)
		})
	}

	t.Run("breaking does not yield the error", func(t *testing.T) {
		// Arrange
		stream := NewMemStream(1, 2).FailWith(srcErr)

		// Act
		var got []iter2Item
		for v, err := range Iter2(context.Background(), stream) {
			got = append(got, iter2Item{v, err})
			break
		}

		// Assert
		assert.Equal(t, []iter2Item{{1, nil}}, got)
	})
}
