package streams

import (
	"bufio"
	"context"
	"fmt"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

func TestScan(t *testing.T) {
	t.Run("yields the tokens split cuts out of the reader", func(t *testing.T) {
		t.Parallel()
		// Arrange
		stream := Scan(strings.NewReader("one two  three"), bufio.ScanWords)

		// Act
		tokens := Collect(t.Context(), stream)

		// Assert
		require.Equal(t, [][]byte{[]byte("one"), []byte("two"), []byte("three")}, tokens)
		require.NoError(t, stream.Err())
	})

	t.Run("a token stays what it was after later tokens are read", func(t *testing.T) {
		t.Parallel()
		// Arrange
		var want [][]byte
		for i := range 2000 {
			want = append(want, fmt.Appendf(nil, "token-%d", i))
		}
		content := string(joinTestTokens(want, ' '))
		stream := Scan(strings.NewReader(content), bufio.ScanWords)

		// Act
		tokens := Collect(t.Context(), stream)

		// Assert
		require.Equal(t, want, tokens)
	})

	t.Run("a token longer than WithScanMaxBytes ends the stream with bufio.ErrTooLong", func(t *testing.T) {
		t.Parallel()
		// Arrange
		stream := Scan(strings.NewReader("ab abcdefgh"), bufio.ScanWords, WithScanMaxBytes(4))

		// Act
		tokens := Collect(t.Context(), stream)

		// Assert
		require.Equal(t, [][]byte{[]byte("ab")}, tokens)
		require.ErrorIs(t, stream.Err(), bufio.ErrTooLong)
	})

	t.Run("a token that ends itself and is longer than WithScanMaxBytes is refused", func(t *testing.T) {
		t.Parallel()
		// Arrange
		stream := Scan(strings.NewReader("abcde"), bufio.ScanBytes, WithScanMaxBytes(0))

		// Act
		tokens := Collect(t.Context(), stream)

		// Assert
		require.Empty(t, tokens)
		require.ErrorIs(t, stream.Err(), bufio.ErrTooLong)
	})

	t.Run("a token of exactly WithScanMaxBytes is read whole", func(t *testing.T) {
		t.Parallel()
		// Arrange
		stream := Scan(strings.NewReader("abcd"), bufio.ScanWords, WithScanMaxBytes(4))

		// Act
		tokens := Collect(t.Context(), stream)

		// Assert
		require.Equal(t, [][]byte{[]byte("abcd")}, tokens)
		require.NoError(t, stream.Err())
	})

	t.Run("ends with the error of the reader", func(t *testing.T) {
		t.Parallel()
		// Arrange
		stream := Scan(iotest.ErrReader(errTestRead), bufio.ScanWords)

		// Act
		tokens := Collect(t.Context(), stream)

		// Assert
		require.Empty(t, tokens)
		require.ErrorIs(t, stream.Err(), errTestRead)
	})
}

func joinTestTokens(tokens [][]byte, sep byte) []byte {
	var joined []byte
	for _, token := range tokens {
		joined = append(joined, token...)
		joined = append(joined, sep)
	}
	return joined
}

// ExampleScan cuts a reader into tokens with a bufio.SplitFunc.
func ExampleScan() {
	stream := Scan(strings.NewReader("GET /users 200"), bufio.ScanWords)

	for stream.Next(context.Background()) {
		fmt.Println(string(stream.Data()))
	}
	// Output:
	// GET
	// /users
	// 200
}
