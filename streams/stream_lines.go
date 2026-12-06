package streams

import (
	"bufio"
	"context"
	"io"
	"math"
)

// Lines creates a new ReadStream that reads lines as strings from an io.Reader,
// without their line ending. The caller owns the reader and closes it.
func Lines(reader io.Reader) ReadStream[string] {
	lines := Scan(reader, bufio.ScanLines, WithScanMaxBytes(math.MaxInt))
	return Map(lines, func(_ context.Context, line []byte) string { return string(line) })
}
