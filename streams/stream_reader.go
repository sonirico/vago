package streams

import (
	"bytes"
	"io"
	"math"
)

// Reader creates a new ReadStream that reads from an io.Reader, one line per
// item with its line ending. The caller owns the reader and closes it.
func Reader(reader io.Reader) ReadStream[[]byte] {
	return Scan(reader, splitLinesWithEnding, WithScanMaxBytes(math.MaxInt))
}

func splitLinesWithEnding(data []byte, atEOF bool) (int, []byte, error) {
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return i + 1, data[:i+1], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}
