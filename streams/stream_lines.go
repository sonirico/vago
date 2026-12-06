package streams

import (
	"bufio"
	"context"
	"errors"
	"io"
	"strings"
)

// LineReaderStream reads lines as strings instead of bytes
type LineReaderStream struct {
	reader  *bufio.Reader
	current string
	err     error
	done    bool
}

// Next reads the next line from the reader
func (r *LineReaderStream) Next(ctx context.Context) bool {
	if r.done {
		return false
	}

	if err := ctx.Err(); err != nil {
		r.err = err
		r.done = true
		return false
	}

	line, err := r.reader.ReadString('\n')
	if err != nil {
		r.done = true
		if !errors.Is(err, io.EOF) {
			r.err = err
			return false
		}
		if len(line) == 0 {
			// EOF with no data, normal end
			return false
		}
		// Last line without newline
	}

	// Remove trailing newline, and \r if present (Windows line endings)
	if strings.HasSuffix(line, "\n") {
		line = strings.TrimSuffix(line, "\n")
		line = strings.TrimSuffix(line, "\r")
	}

	r.current = line
	return true
}

// Data returns the current line
func (r *LineReaderStream) Data() string {
	return r.current
}

// Err returns the terminal error, nil on clean exhaustion
func (r *LineReaderStream) Err() error {
	return r.err
}

// Lines creates a new ReadStream that reads lines as strings from an io.Reader.
// The caller owns the reader and closes it.
func Lines(reader io.Reader) ReadStream[string] {
	return &LineReaderStream{
		reader: bufio.NewReader(reader),
	}
}
