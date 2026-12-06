package streams

import (
	"context"
	"fmt"
	"testing"
)

func TestFilterStream(t *testing.T) {
	// Test filtering integers
	sourceData := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	source := NewMemStream(sourceData...)

	// Filter even numbers
	evenFilter := func(_ context.Context, n int) bool { return n%2 == 0 }
	filtered := Filter(source, evenFilter)

	result, err := Consume(context.Background(), filtered)
	if err != nil {
		t.Fatalf("Failed to consume filtered stream: %v", err)
	}

	expected := []int{2, 4, 6, 8, 10}
	if len(result) != len(expected) {
		t.Fatalf("Expected %d items, got %d", len(expected), len(result))
	}

	for i, expectedVal := range expected {
		if result[i] != expectedVal {
			t.Errorf("Expected item %d to be %d, got %d", i, expectedVal, result[i])
		}
	}
}

func TestFilterStreamStrings(t *testing.T) {
	// Test filtering strings
	sourceData := []string{"hello", "world", "test", "filter", "stream"}
	source := NewMemStream(sourceData...)

	// Filter strings with length > 4
	lengthFilter := func(_ context.Context, s string) bool { return len(s) > 4 }
	filtered := Filter(source, lengthFilter)

	result, err := Consume(context.Background(), filtered)
	if err != nil {
		t.Fatalf("Failed to consume filtered stream: %v", err)
	}

	expected := []string{"hello", "world", "filter", "stream"}
	if len(result) != len(expected) {
		t.Fatalf("Expected %d items, got %d", len(expected), len(result))
	}

	for i, expectedVal := range expected {
		if result[i] != expectedVal {
			t.Errorf("Expected item %d to be %s, got %s", i, expectedVal, result[i])
		}
	}
}

func TestFilterStreamEmpty(t *testing.T) {
	// Test filtering that results in empty stream
	sourceData := []int{1, 3, 5, 7, 9}
	source := NewMemStream(sourceData...)

	// Filter even numbers (none exist)
	evenFilter := func(_ context.Context, n int) bool { return n%2 == 0 }
	filtered := Filter(source, evenFilter)

	result, err := Consume(context.Background(), filtered)
	if err != nil {
		t.Fatalf("Failed to consume filtered stream: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected empty result, got %d items", len(result))
	}
}

func TestFilterStreamAll(t *testing.T) {
	// Test filtering that keeps all items
	sourceData := []int{2, 4, 6, 8, 10}
	source := NewMemStream(sourceData...)

	// Filter even numbers (all are even)
	evenFilter := func(_ context.Context, n int) bool { return n%2 == 0 }
	filtered := Filter(source, evenFilter)

	result, err := Consume(context.Background(), filtered)
	if err != nil {
		t.Fatalf("Failed to consume filtered stream: %v", err)
	}

	if len(result) != len(sourceData) {
		t.Fatalf("Expected %d items, got %d", len(sourceData), len(result))
	}

	for i, expectedVal := range sourceData {
		if result[i] != expectedVal {
			t.Errorf("Expected item %d to be %d, got %d", i, expectedVal, result[i])
		}
	}
}

func TestFilterStreamChaining(t *testing.T) {
	// Test chaining filter with mapper
	sourceData := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	source := NewMemStream(sourceData...)

	// First filter even numbers
	evenFilter := func(_ context.Context, n int) bool { return n%2 == 0 }
	filtered := Filter(source, evenFilter)

	// Then map to double the values
	doubler := func(_ context.Context, n int) int { return n * 2 }
	mapped := Map(filtered, doubler)

	result, err := Consume(context.Background(), mapped)
	if err != nil {
		t.Fatalf("Failed to consume chained stream: %v", err)
	}

	expected := []int{4, 8, 12, 16, 20} // Even numbers doubled
	if len(result) != len(expected) {
		t.Fatalf("Expected %d items, got %d", len(expected), len(result))
	}

	for i, expectedVal := range expected {
		if result[i] != expectedVal {
			t.Errorf("Expected item %d to be %d, got %d", i, expectedVal, result[i])
		}
	}
}

func TestFilterStreamInterface(t *testing.T) {
	// Test that Filter returns ReadStream interface
	var _ ReadStream[int] = Filter[int](NewMemStream[int](), nil)
}

func TestFilterStreamIterator(t *testing.T) {
	// Test using Filter with iterator
	sourceData := []int{1, 2, 3, 4, 5}
	source := NewMemStream(sourceData...)

	// Filter odd numbers
	oddFilter := func(_ context.Context, n int) bool { return n%2 == 1 }
	filtered := Filter(source, oddFilter)

	var result []int
	for value := range Iter(context.Background(), filtered) {
		result = append(result, value)
	}

	expected := []int{1, 3, 5}
	if len(result) != len(expected) {
		t.Fatalf("Expected %d items, got %d", len(expected), len(result))
	}

	for i, expectedVal := range expected {
		if result[i] != expectedVal {
			t.Errorf("Expected item %d to be %d, got %d", i, expectedVal, result[i])
		}
	}
}

// ExampleFilter demonstrates filtering a stream of integers to keep only even numbers.
func ExampleFilter() {
	// Create a stream from a slice of integers
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	stream := NewMemStream(data...)

	// Filter to keep only even numbers
	evenStream := Filter(stream, func(_ context.Context, n int) bool {
		return n%2 == 0
	})

	// Collect the results
	result, _ := Consume(context.Background(), evenStream)
	fmt.Println(result)
	// Output: [2 4 6 8 10]
}
