package streams

import (
	"bufio"
	"bytes"
	"io"
)

// Delimited returns a ReadStream of the chunks of reader that delim separates,
// without delim. What follows the last delim is the last chunk, unless it is
// empty. It takes the options of Scan. The caller owns the reader and closes it.
func Delimited(reader io.Reader, delim byte, opts ...ScanOpt) ReadStream[[]byte] {
	return Scan(reader, newDelimitedSplit(delim), opts...)
}

func newDelimitedSplit(delim byte) bufio.SplitFunc {
	return func(data []byte, atEOF bool) (int, []byte, error) {
		if i := bytes.IndexByte(data, delim); i >= 0 {
			return i + 1, data[:i], nil
		}
		if atEOF && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil
	}
}
