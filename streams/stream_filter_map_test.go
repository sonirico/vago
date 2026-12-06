package streams

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/sonirico/vago/fp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func upperIfNotSkipped(_ context.Context, item string) (string, bool) {
	if item == "skip" {
		return "", false
	}
	return strings.ToUpper(item), true
}

func TestFilterMap(t *testing.T) {
	type testCase struct {
		name      string
		items     []string
		err       error
		wantItems []string
		wantErr   error
	}
	tests := []testCase{
		{
			name:      "keeps only accepted items, mapped, in order",
			items:     []string{"a", "skip", "b", "skip", "skip", "c"},
			wantItems: []string{"A", "B", "C"},
		},
		{
			name:  "yields nothing when no item is accepted",
			items: []string{"skip", "skip"},
		},
		{
			name:      "passes the source terminal error through",
			items:     []string{"a", "skip"},
			err:       errors.New("boom"),
			wantItems: []string{"A"},
			wantErr:   errors.New("boom"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			stream := FilterMap(NewMemStream(tc.items...).FailWith(tc.err), upperIfNotSkipped)

			// Act
			items := Collect(t.Context(), stream)

			// Assert
			require.Equal(t, tc.wantItems, items)
			if tc.wantErr == nil {
				require.NoError(t, stream.Err())
			} else {
				require.EqualError(t, stream.Err(), tc.wantErr.Error())
			}
		})
	}

	t.Run("the mapper receives the ctx passed to Next", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx := context.WithValue(t.Context(), testCtxKey{}, "marker")
		var got any
		stream := FilterMap(NewMemStream("a"), func(ctx context.Context, item string) (string, bool) {
			got = ctx.Value(testCtxKey{})
			return item, true
		})

		// Act
		require.True(t, stream.Next(ctx))

		// Assert
		require.Equal(t, "marker", got)
	})
}

func TestFilterMapOptStream(t *testing.T) {
	// Test filtering integers
	sourceData := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	source := NewMemStream(sourceData...)

	// return even numbers as string
	evenFilterMap := func(_ context.Context, n int) fp.Option[string] {
		if n%2 == 1 {
			return fp.None[string]()
		}

		return fp.Some(strconv.FormatInt(int64(n), 10))
	}
	filtered := FilterMapOpt(source, evenFilterMap)

	result, err := Consume(context.Background(), filtered)
	if err != nil {
		t.Fatalf("Failed to consume filtered stream: %v", err)
	}

	expected := []string{"2", "4", "6", "8", "10"}

	assert.Lenf(t, result, len(expected), "Expected %d items, got %d", len(expected), len(result))
	assert.EqualValues(t, expected, result, "Filtered items do not match expected values")
}

func TestFilterMapOptStreamEmpty(t *testing.T) {
	// Test filtering integers
	sourceData := []int{1, 3, 5, 7, 9}
	source := NewMemStream(sourceData...)

	// return even numbers as string
	evenFilterMap := func(_ context.Context, n int) fp.Option[string] {
		if n%2 == 1 {
			return fp.None[string]()
		}

		return fp.Some(strconv.FormatInt(int64(n), 10))
	}
	filtered := FilterMapOpt(source, evenFilterMap)

	result, err := Consume(context.Background(), filtered)
	if err != nil {
		t.Fatalf("Failed to consume filtered stream: %v", err)
	}

	assert.Len(t, result, 0, "Expected no items, got %d", len(result))
}

// ExampleFilterMap demonstrates filtering and transforming elements in a single step.
func ExampleFilterMap() {
	// Create a stream from a slice of integers
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	stream := NewMemStream(data...)

	// Filter even numbers and convert them to strings
	evenStrings := FilterMap(stream, func(_ context.Context, n int) (string, bool) {
		if n%2 == 0 {
			return strconv.Itoa(n), true
		}
		return "", false
	})

	// Collect the results
	result, _ := Consume(context.Background(), evenStrings)
	fmt.Println(result)
	// Output: [2 4 6 8 10]
}
