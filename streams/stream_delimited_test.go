package streams

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDelimited(t *testing.T) {
	type testCase struct {
		name    string
		content string
		want    [][]byte
	}
	tests := []testCase{
		{
			name:    "yields the chunks between delimiters, without them",
			content: "a;bc;d",
			want:    [][]byte{[]byte("a"), []byte("bc"), []byte("d")},
		},
		{
			name:    "a delimiter at the end adds no empty chunk",
			content: "a;bc;",
			want:    [][]byte{[]byte("a"), []byte("bc")},
		},
		{
			name:    "two delimiters in a row hold an empty chunk",
			content: "a;;b",
			want:    [][]byte{[]byte("a"), {}, []byte("b")},
		},
		{
			name:    "an empty reader yields nothing",
			content: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			// Arrange
			stream := Delimited(strings.NewReader(tc.content), ';')

			// Act
			chunks := Collect(t.Context(), stream)

			// Assert
			require.Equal(t, tc.want, chunks)
			require.NoError(t, stream.Err())
		})
	}
}

// ExampleDelimited reads the chunks a byte separates.
func ExampleDelimited() {
	stream := Delimited(strings.NewReader("alpha;beta;gamma"), ';')

	for stream.Next(context.Background()) {
		fmt.Println(string(stream.Data()))
	}
	// Output:
	// alpha
	// beta
	// gamma
}
