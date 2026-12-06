package streams

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConsume(t *testing.T) {
	tests := []struct {
		name     string
		stream   *MemStream[int]
		expected []int
		wantErr  error
	}{
		{
			name:     "Stream with data",
			stream:   NewMemStream([]int{1, 2, 3, 4, 5}...),
			expected: []int{1, 2, 3, 4, 5},
			wantErr:  nil,
		},
		{
			name:     "Empty stream",
			stream:   NewMemStream([]int{}...),
			expected: []int{},
			wantErr:  nil,
		},
		{
			name:     "Stream with generic error (should return data read so far)",
			stream:   NewMemStream([]int{100, 200}...).FailWith(errors.New("stream error")),
			expected: []int{100, 200},
			wantErr:  errors.New("stream error"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Consume(context.Background(), tc.stream)

			assert.Len(t, result, len(tc.expected), "Result does not match expected output")
			if len(tc.expected) > 0 {
				assert.Equal(t, tc.expected, result, "Result does not match expected output")
			}

			if tc.wantErr != nil {
				assert.Error(t, err, "Expected an error but got nil")
				assert.EqualError(t, err, tc.wantErr.Error(), "Unexpected error message")
			} else {
				assert.NoError(t, err, "Did not expect an error but got one")
			}
		})
	}
}

// TestStreamPatterns demonstrates the three main stream patterns:
// 1. read -> write (simple pipe)
// 2. read -> filter -> map -> write (chained transformations)
// 3. read -> multiple writes (Multicast)
func TestStreamPatterns(t *testing.T) {
	t.Run("Simple Pipe (read -> write)", func(t *testing.T) {
		// Create source data
		sourceData := []string{"hello", "world", "golang", "streams"}
		src := NewMemStream(sourceData...)

		// Create destination
		dst := NewMemSink[string]()

		// Simple pipe: read -> write
		err := Pipe(context.Background(), src, dst)
		if err != nil {
			t.Fatalf("Pipe failed: %v", err)
		}

		t.Logf("Piped %d items", len(dst.Items()))

		// Verify all items were copied
		result := dst.Items()
		if len(result) != len(sourceData) {
			t.Errorf("Expected %d items, got %d", len(sourceData), len(result))
		}
	})

	t.Run("Chained Transformations (read -> filter -> map -> write)", func(t *testing.T) {
		// Create source data
		sourceData := []string{"hello", "world", "go", "programming", "test", "filter"}
		src := NewMemStream(sourceData...)

		// Chain transformations: filter strings with length > 3
		filtered := Filter(src, func(_ context.Context, s string) bool { return len(s) > 3 })

		// Then map to uppercase
		mapped := Map(filtered, func(_ context.Context, s string) string { return strings.ToUpper(s) })

		// Write to destination
		dst := NewMemSink[string]()
		err := Pipe(context.Background(), mapped, dst)
		if err != nil {
			t.Fatalf("Chained pipe failed: %v", err)
		}

		t.Logf("Processed %d items through filter+map chain", len(dst.Items()))

		// Verify transformation
		result := dst.Items()
		expected := []string{"HELLO", "WORLD", "PROGRAMMING", "TEST", "FILTER"}

		if len(result) != len(expected) {
			t.Errorf("Expected %d items, got %d", len(expected), len(result))
		}

		for i, expectedVal := range expected {
			if result[i] != expectedVal {
				t.Errorf("Expected item %d to be %s, got %s", i, expectedVal, result[i])
			}
		}
	})

	t.Run("Multicast (read -> multiple writes)", func(t *testing.T) {
		// Create source data
		sourceData := []int{1, 2, 3, 4, 5}
		src := NewMemStream(sourceData...)

		// Create multiple destinations
		dst1 := NewMemSink[int]()
		dst2 := NewMemSink[int]()
		dst3 := NewMemSink[int]()

		// Multicast: read -> multiple writes
		err := Multicast(context.Background(), src, dst1, dst2, dst3)
		if err != nil {
			t.Fatalf("Multicast failed: %v", err)
		}

		// Verify all destinations have the same data
		destinations := []*MemSink[int]{dst1, dst2, dst3}
		for i, dst := range destinations {
			result := dst.Items()
			if len(result) != len(sourceData) {
				t.Errorf(
					"Destination %d: expected %d items, got %d",
					i,
					len(sourceData),
					len(result),
				)
			}

			for j, expectedVal := range sourceData {
				if result[j] != expectedVal {
					t.Errorf(
						"Destination %d, item %d: expected %d, got %d",
						i,
						j,
						expectedVal,
						result[j],
					)
				}
			}
		}
	})
}

// TestRealWorldExample shows a practical example combining all patterns
func TestRealWorldExample(t *testing.T) {
	// Simulate processing a log of user actions
	type UserAction struct {
		User   string
		Action string
		Score  int
	}

	// Source data
	actions := []UserAction{
		{"alice", "login", 1},
		{"bob", "purchase", 10},
		{"charlie", "view", 1},
		{"alice", "purchase", 15},
		{"bob", "logout", 1},
		{"david", "purchase", 25},
		{"alice", "view", 1},
	}

	src := NewMemStream(actions...)

	// Filter only high-value actions (score > 5)
	highValueFilter := func(_ context.Context, action UserAction) bool { return action.Score > 5 }
	filtered := Filter(src, highValueFilter)

	// Map to user names only
	userMapper := func(_ context.Context, action UserAction) string { return action.User }
	mapped := Map(filtered, userMapper)

	// Write to multiple destinations:
	// 1. All high-value users
	allUsers := NewMemSink[string]()
	// 2. Alert system (same data)
	alertSystem := NewMemSink[string]()

	// Process: read -> filter -> map -> Multicast to multiple writes
	err := Multicast(context.Background(), mapped, allUsers, alertSystem)
	if err != nil {
		t.Fatalf("Real world example failed: %v", err)
	}

	// Verify results
	expectedUsers := []string{"bob", "alice", "david"}

	for i, dst := range []*MemSink[string]{allUsers, alertSystem} {
		result := dst.Items()
		if len(result) != len(expectedUsers) {
			t.Errorf(
				"Destination %d: expected %d users, got %d",
				i,
				len(expectedUsers),
				len(result),
			)
		}

		for j, expectedUser := range expectedUsers {
			if result[j] != expectedUser {
				t.Errorf(
					"Destination %d, user %d: expected %s, got %s",
					i,
					j,
					expectedUser,
					result[j],
				)
			}
		}
	}
}

func TestWriteSeq(t *testing.T) {
	t.Run("Write sequence from slice", func(t *testing.T) {
		stream := NewMemSink[int]()
		items := []int{1, 2, 3, 4, 5}

		err := WriteSeq(context.Background(), stream, slices.Values(items))
		assert.NoError(t, err, "Should write sequence without error")

		result := stream.Items()
		assert.Equal(t, items, result, "Should write all items in sequence")
	})

	t.Run("Write empty sequence", func(t *testing.T) {
		stream := NewMemSink[string]()
		items := []string{}

		err := WriteSeq(context.Background(), stream, slices.Values(items))
		assert.NoError(t, err, "Should handle empty sequence")

		result := stream.Items()
		assert.Empty(t, result, "Should have no items")
	})

	t.Run("Stream with write error", func(t *testing.T) {
		stream := NewMemSink[int]()
		stream.FailWith(errors.New("write error"))
		items := []int{1, 2, 3}

		err := WriteSeq(context.Background(), stream, slices.Values(items))
		assert.Error(t, err, "Should return error on write failure")
		assert.Contains(t, err.Error(), "write error", "Should contain write error message")
	})
}

func TestWriteSeqKeys(t *testing.T) {
	t.Run("Write keys from map", func(t *testing.T) {
		stream := NewMemSink[string]()
		data := map[string]int{
			"apple":  1,
			"banana": 2,
			"cherry": 3,
		}

		err := WriteSeqKeys(context.Background(), stream, maps.All(data))
		assert.NoError(t, err, "Should write keys without error")

		result := stream.Items()
		assert.Len(t, result, 3, "Should write all keys")

		// Check that all keys are present (order may vary)
		for key := range data {
			assert.Contains(t, result, key, "Should contain key %s", key)
		}
	})
}

func TestWriteSeqValues(t *testing.T) {
	t.Run("Write values from map", func(t *testing.T) {
		stream := NewMemSink[int]()
		data := map[string]int{
			"apple":  1,
			"banana": 2,
			"cherry": 3,
		}

		err := WriteSeqValues(context.Background(), stream, maps.All(data))
		assert.NoError(t, err, "Should write values without error")

		result := stream.Items()
		assert.Len(t, result, 3, "Should write all values")

		// Check that all values are present (order may vary)
		for _, value := range data {
			assert.Contains(t, result, value, "Should contain value %d", value)
		}
	})
}

func TestPipeErrorHandling(t *testing.T) {
	t.Run("Source stream error", func(t *testing.T) {
		src := NewMemStream([]int{1, 2}...).FailWith(errors.New("source error"))
		dst := NewMemSink[int]()

		err := Pipe(context.Background(), src, dst)
		assert.EqualError(t, err, "source error", "Should return the source terminal error")
	})

	t.Run("Destination stream error", func(t *testing.T) {
		src := NewMemStream([]int{1, 2, 3}...)
		dst := NewMemSink[int]()
		dst.FailWith(errors.New("write error"))

		err := Pipe(context.Background(), src, dst)
		assert.Error(t, err, "Should return error from destination")
		assert.Contains(t, err.Error(), "write error", "Should contain write error message")
	})

	t.Run("Successful pipe", func(t *testing.T) {
		src := NewMemStream([]int{1, 2, 3, 4, 5}...)
		dst := NewMemSink[int]()

		err := Pipe(context.Background(), src, dst)
		assert.NoError(t, err, "Should pipe successfully")

		result := dst.Items()
		assert.Equal(t, []int{1, 2, 3, 4, 5}, result, "Should pipe all items")
	})
}

func TestMulticastErrorHandling(t *testing.T) {
	t.Run("No destinations", func(t *testing.T) {
		src := NewMemStream([]int{1, 2, 3}...)

		err := Multicast(context.Background(), src)
		assert.NoError(t, err, "Should handle no destinations")
	})

	t.Run("Source stream error", func(t *testing.T) {
		src := NewMemStream([]int{1, 2}...).FailWith(errors.New("source error"))
		dst1 := NewMemSink[int]()
		dst2 := NewMemSink[int]()

		err := Multicast(context.Background(), src, dst1, dst2)
		assert.EqualError(t, err, "source error", "Should return the source terminal error")
		assert.Equal(t, []int{1, 2}, dst1.Items(), "Should deliver the items read before the error")
		assert.Equal(t, []int{1, 2}, dst2.Items(), "Should deliver the items read before the error")
	})

	t.Run("Destination stream error", func(t *testing.T) {
		src := NewMemStream([]int{1, 2, 3}...)
		dst1 := NewMemSink[int]()
		dst2 := NewMemSink[int]()
		dst2.FailWith(errors.New("write error"))

		err := Multicast(context.Background(), src, dst1, dst2)
		assert.Error(t, err, "Should return error from destination")
		assert.Contains(
			t,
			err.Error(),
			"write error to destination 1",
			"Should contain specific destination error",
		)
	})

	t.Run("Successful Multicast", func(t *testing.T) {
		src := NewMemStream([]int{1, 2, 3}...)
		dst1 := NewMemSink[int]()
		dst2 := NewMemSink[int]()
		dst3 := NewMemSink[int]()

		err := Multicast(context.Background(), src, dst1, dst2, dst3)
		assert.NoError(t, err, "Should Multicast successfully")

		// Verify all destinations have the same data
		expected := []int{1, 2, 3}
		assert.Equal(t, expected, dst1.Items(), "Destination 1 should have all items")
		assert.Equal(t, expected, dst2.Items(), "Destination 2 should have all items")
		assert.Equal(t, expected, dst3.Items(), "Destination 3 should have all items")
	})
}

// Mock types for testing
type utilsTestMarshaler struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// ExamplePipe demonstrates piping data from one stream to another.
func ExamplePipe() {
	// Create a source stream
	data := []string{"hello", "world", "from", "streams"}
	source := NewMemStream(data...)

	// Create a destination
	dest := NewMemSink[string]()

	// Pipe data from source to destination
	err := Pipe(context.Background(), source, dest)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Items: %v\n", dest.Items())
	// Output:
	// Items: [hello world from streams]
}

// ExampleMulticast demonstrates broadcasting a stream to multiple destinations.
func ExampleMulticast() {
	// Create a stream of numbers
	reader := strings.NewReader("1\n2\n3\n4\n5")
	source := Lines(reader)

	// Create two memory sinks to collect data separately
	dest1 := NewMemSink[string]()
	dest2 := NewMemSink[string]()

	// Multicast the stream to both destinations
	err := Multicast(context.Background(), source, dest1, dest2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Dest1 data: %v\n", dest1.Items())
	fmt.Printf("Dest2 data: %v\n", dest2.Items())

	// Output:
	// Dest1 data: [1 2 3 4 5]
	// Dest2 data: [1 2 3 4 5]
}

// ExampleWriteAll demonstrates writing a slice to a stream.
func ExampleWriteAll() {
	// Create data to write
	data := []string{"hello", "world", "streams"}

	// Create a memory sink
	writer := NewMemSink[string]()

	// Write all data
	err := WriteAll(context.Background(), writer, data)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Items: %v\n", writer.Items())
	// Output:
	// Items: [hello world streams]
}

// Simple transform implementation for example
type simpleTransform struct {
	stream ReadStream[[]byte]
}

func (t *simpleTransform) WriteTo(ctx context.Context, w io.Writer) (int64, error) {
	var total int64
	for t.stream.Next(ctx) {
		data := t.stream.Data()
		n, err := w.Write(data)
		if err != nil {
			return total, err
		}
		total += int64(n)
	}
	return total, t.stream.Err()
}

func ExampleConsume() {
	// Create a stream with some data
	data := []int{1, 2, 3, 4, 5}
	stream := NewMemStream(data...)

	// Consume all items from the stream
	items, err := Consume(context.Background(), stream)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Consumed items:", items)
	// Output: Consumed items: [1 2 3 4 5]
}

func ExampleWriteSeq() {
	// Create a destination
	dst := NewMemSink[string]()

	// Create an iterator with some data
	words := []string{"hello", "world", "from", "iterator"}

	// Write all items from the iterator
	err := WriteSeq(context.Background(), dst, slices.Values(words))
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Items written:", dst.Items())
	// Output: Items written: [hello world from iterator]
}
