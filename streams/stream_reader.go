package streams

import (
	"bufio"
	"context"
	"errors"
	"io"
)

// ReaderStream is a ReadStream implementation that reads from an io.Reader.
// This is useful for reading streams of bytes from files, network connections, etc.
type ReaderStream struct {
	reader  *bufio.Reader
	current []byte
	err     error
	done    bool
}

// Next reads the next chunk of data from the reader
func (r *ReaderStream) Next(ctx context.Context) bool {
	if r.done {
		return false
	}

	if err := ctx.Err(); err != nil {
		r.err = err
		r.done = true
		return false
	}

	line, err := r.reader.ReadBytes('\n')
	if err != nil {
		r.done = true
		if !errors.Is(err, io.EOF) {
			r.err = err
			return false
		}
		if len(line) > 0 {
			// Handle last line without newline
			r.current = line
			return true
		}
		return false
	}

	r.current = line
	return true
}

// Data returns the current chunk of data
func (r *ReaderStream) Data() []byte {
	return r.current
}

// Err returns the terminal error, nil on clean exhaustion
func (r *ReaderStream) Err() error {
	return r.err
}

// Reader creates a new ReadStream that reads from an io.Reader. The caller owns
// the reader and closes it.
func Reader(reader io.Reader) ReadStream[[]byte] {
	return &ReaderStream{
		reader: bufio.NewReader(reader),
	}
}
