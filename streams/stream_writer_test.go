package streams

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingWriter struct {
	err   error
	calls int
}

func (w *failingWriter) Write([]byte) (int, error) {
	w.calls++
	return 0, w.err
}

func TestWriterStream(t *testing.T) {
	var buf bytes.Buffer
	stream := Writer(&buf)

	// Test writing data
	testData := [][]byte{
		[]byte("hello "),
		[]byte("world"),
		[]byte("!"),
	}

	for _, data := range testData {
		err := stream.Write(context.Background(), data)
		require.NoError(t, err, "Should write data without error")
	}

	// Check the buffer content
	expected := "hello world!"
	assert.Equal(t, expected, buf.String(), "Buffer should contain expected content")

	// Test Flush
	assert.NoError(t, stream.Flush(context.Background()), "Flush should not return error for bytes.Buffer")

	// Verify the actual buffer size matches
	assert.Equal(t, int64(len(expected)), int64(buf.Len()), "Buffer size should match expected bytes")
}

func TestWriterStreamFlush(t *testing.T) {
	var buf bytes.Buffer
	stream := Writer(bufio.NewWriter(&buf))

	require.NoError(t, stream.Write(context.Background(), []byte("hello")))
	assert.Empty(t, buf.String(), "Buffered writer should hold the data until flushed")

	require.NoError(t, stream.Flush(context.Background()))
	assert.Equal(t, "hello", buf.String(), "Flush should reach the buffered writer")
}

func TestWriterStreamStickyError(t *testing.T) {
	writeErr := errors.New("write failed")
	dst := &failingWriter{err: writeErr}
	stream := Writer(dst)

	err := stream.Write(context.Background(), []byte("a"))
	assert.ErrorIs(t, err, writeErr, "Should return the writer error")

	err = stream.Write(context.Background(), []byte("b"))
	assert.ErrorIs(t, err, writeErr, "Should keep failing")
	assert.Equal(t, 1, dst.calls, "Should not touch the writer after a failure")

	assert.ErrorIs(t, stream.Flush(context.Background()), writeErr, "Flush should report the sticky error")
}

func TestWriterStreamInterface(t *testing.T) {
	// Test that MemSink implements WriteStream interface
	var _ WriteStream[string] = &MemSink[string]{}

	// Test that WriterStream implements Sink interface for []byte
	var _ Sink[[]byte] = &WriterStream{}
}

func TestWriteAll(t *testing.T) {
	stream := NewMemSink[int]()
	items := []int{1, 2, 3, 4, 5}

	err := WriteAll(context.Background(), stream, items)
	require.NoError(t, err, "WriteAll should succeed")

	result := stream.Items()
	require.Len(t, result, len(items), "Should have all items")

	for i, expected := range items {
		assert.Equal(t, expected, result[i], "Item %d should match", i)
	}
}

func TestPipeStream(t *testing.T) {
	// Create source data
	sourceItems := []string{"hello", "world", "test"}
	src := NewMemStream(sourceItems...)

	// Create destination stream
	dst := NewMemSink[string]()

	// Copy from source to destination
	err := Pipe(context.Background(), src, dst)
	require.NoError(t, err, "Pipe should succeed")

	// Verify the copy
	result := dst.Items()
	require.Len(t, result, len(sourceItems), "Should have all source items")

	for i, expected := range sourceItems {
		assert.Equal(t, expected, result[i], "Item %d should match", i)
	}
}
