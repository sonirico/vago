package streams

import (
	"context"
	"io"
)

// flusher is implemented by writers that buffer output, such as bufio.Writer.
type flusher interface {
	Flush() error
}

// WriterStream is a Sink implementation that writes to an io.Writer
// This is useful for writing streams of bytes or strings to files, network connections, etc.
// The caller owns the writer and closes it.
type WriterStream struct {
	writer io.Writer
	err    error
}

// Write writes data to the underlying io.Writer. A failed Write keeps failing.
func (w *WriterStream) Write(ctx context.Context, data []byte) error {
	if w.err != nil {
		return w.err
	}

	if _, err := w.writer.Write(data); err != nil {
		w.err = err
	}
	return w.err
}

// Flush flushes the writer if it implements Flush() error
func (w *WriterStream) Flush(ctx context.Context) error {
	if w.err != nil {
		return w.err
	}

	if f, ok := w.writer.(flusher); ok {
		w.err = f.Flush()
	}
	return w.err
}

// Writer creates a new Sink that writes to an io.Writer
func Writer(writer io.Writer) *WriterStream {
	return &WriterStream{
		writer: writer,
	}
}

var _ Sink[[]byte] = new(WriterStream)
