package streams

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMap(t *testing.T) {
	type testCase struct {
		name      string
		items     []string
		err       error
		wantItems []string
		wantErr   error
	}
	tests := []testCase{
		{
			name:      "maps every item in order",
			items:     []string{"a", "b", "c"},
			wantItems: []string{"A", "B", "C"},
		},
		{
			name:  "yields nothing for an empty source",
			items: nil,
		},
		{
			name:      "passes the source terminal error through after the mapped items",
			items:     []string{"a"},
			err:       errors.New("boom"),
			wantItems: []string{"A"},
			wantErr:   errors.New("boom"),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			stream := Map(NewMemStream(tc.items...).FailWith(tc.err), func(_ context.Context, item string) string { return strings.ToUpper(item) })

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

	t.Run("mapper runs once per item regardless of Data calls", func(t *testing.T) {
		t.Parallel()
		// Arrange
		calls := 0
		stream := Map(NewMemStream("a", "b"), func(_ context.Context, item string) string {
			calls++
			return strings.ToUpper(item)
		})

		// Act - read each item twice
		var reads []string
		for stream.Next(t.Context()) {
			reads = append(reads, stream.Data(), stream.Data())
		}

		// Assert
		require.Equal(t, []string{"A", "A", "B", "B"}, reads)
		require.Equal(t, 2, calls)
	})

	t.Run("the mapper receives the ctx passed to Next", func(t *testing.T) {
		t.Parallel()
		// Arrange
		ctx := context.WithValue(t.Context(), testCtxKey{}, "marker")
		var got any
		stream := Map(NewMemStream("a"), func(ctx context.Context, item string) string {
			got = ctx.Value(testCtxKey{})
			return item
		})

		// Act
		require.True(t, stream.Next(ctx))

		// Assert
		require.Equal(t, "marker", got)
	})
}

type testCtxKey struct{}

// ExampleMap demonstrates transforming elements in a stream.
func ExampleMap() {
	// Create a stream from a slice of integers
	data := []int{1, 2, 3, 4, 5}
	stream := NewMemStream(data...)

	// Transform integers to their string representation
	stringStream := Map(stream, func(_ context.Context, n int) string {
		return fmt.Sprintf("number_%d", n)
	})

	// Collect the results
	result, _ := Consume(context.Background(), stringStream)
	fmt.Println(result)
	// Output: [number_1 number_2 number_3 number_4 number_5]
}
