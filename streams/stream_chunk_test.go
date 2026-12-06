package streams

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChunk(t *testing.T) {
	type testCase struct {
		name            string
		inputItems      []int
		inputErr        error
		chunkSize       int
		expectedBatches [][]int
		expectedErr     error
	}

	var (
		errStream  = errors.New("stream error")
		errNoItems = errors.New("no items and error")
	)

	testCases := []testCase{
		{
			name:            "Empty input",
			inputItems:      []int{},
			chunkSize:       3,
			expectedBatches: [][]int{},
			expectedErr:     nil,
		},
		{
			name:            "Fewer than chunkSize",
			inputItems:      []int{1, 2},
			chunkSize:       3,
			expectedBatches: [][]int{{1, 2}},
			expectedErr:     nil,
		},
		{
			name:            "Exactly one chunk",
			inputItems:      []int{1, 2, 3},
			chunkSize:       3,
			expectedBatches: [][]int{{1, 2, 3}},
			expectedErr:     nil,
		},
		{
			name:            "Multiple full chunks",
			inputItems:      []int{1, 2, 3, 4, 5, 6},
			chunkSize:       3,
			expectedBatches: [][]int{{1, 2, 3}, {4, 5, 6}},
			expectedErr:     nil,
		},
		{
			name:            "Multiple chunks with a remainder",
			inputItems:      []int{1, 2, 3, 4, 5},
			chunkSize:       3,
			expectedBatches: [][]int{{1, 2, 3}, {4, 5}},
			expectedErr:     nil,
		},
		{
			name:            "Chunk size below one yields singletons",
			inputItems:      []int{1, 2, 3},
			chunkSize:       0,
			expectedBatches: [][]int{{1}, {2}, {3}},
			expectedErr:     nil,
		},
		{
			name:            "Error scenario at end",
			inputItems:      []int{1, 2, 3},
			chunkSize:       2,
			expectedBatches: [][]int{{1, 2}, {3}},
			inputErr:        errStream,
			expectedErr:     errStream,
		},
		{
			name:            "Error scenario with no items returned",
			inputItems:      []int{},
			chunkSize:       2,
			inputErr:        errNoItems,
			expectedBatches: [][]int{},
			expectedErr:     errNoItems,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mem := NewMemStream(tc.inputItems...).FailWith(tc.inputErr)
			chunks := Chunk(mem, tc.chunkSize)

			gotBatches := make([][]int, 0)

			// Act
			for chunks.Next(context.Background()) {
				gotBatches = append(gotBatches, chunks.Data())
			}

			// Assert
			assert.ErrorIs(t, chunks.Err(), tc.expectedErr)
			assert.Equal(t, tc.expectedBatches, gotBatches)
		})
	}
}

func TestChunkFactory(t *testing.T) {
	// Arrange
	factory := ChunkFactory(
		func(rc io.ReadCloser) ReadStream[string] { return Lines(rc) },
		2,
	)
	stream := factory(io.NopCloser(strings.NewReader("a\nb\nc\n")))

	// Act
	result, err := Consume(context.Background(), stream)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"a", "b"}, {"c"}}, result)
}

// ExampleChunk demonstrates grouping stream elements into chunks of a fixed size.
func ExampleChunk() {
	// Create a stream from a slice of integers
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	stream := NewMemStream(data...)

	// Group into chunks of 3
	chunkStream := Chunk(stream, 3)

	// Collect the results
	result, _ := Consume(context.Background(), chunkStream)
	for i, chunk := range result {
		fmt.Printf("Chunk %d: %v\n", i+1, chunk)
	}
	// Output:
	// Chunk 1: [1 2 3]
	// Chunk 2: [4 5 6]
	// Chunk 3: [7 8 9]
	// Chunk 4: [10]
}
