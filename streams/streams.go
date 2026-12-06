// Package streams provides interfaces and types for reading and writing streams of data.
package streams

import (
	"context"
	"io"
)

type (
	// ReadStream is a pull-based sequence of items consumed one at a time.
	//
	// The canonical consumption loop is:
	//
	//	for s.Next(ctx) {
	//	    item := s.Data()
	//	    ...
	//	}
	//	if err := s.Err(); err != nil {
	//	    ...
	//	}
	//
	// Next advances to the next item, returning false when the stream is
	// exhausted, fails, or the context is cancelled. Data returns the item Next
	// advanced to; it is only valid after a Next call that returned true. Err
	// returns the terminal error, nil on clean exhaustion.
	ReadStream[T any] interface {
		Next(ctx context.Context) bool
		Data() T
		Err() error
	}

	// WriteStream is a push-based sink for items delivered one at a time, the
	// write-side dual of ReadStream.
	//
	// Write pushes the item into the sink and returns the sink's error if the push
	// fails. A sink that blocks gives up when ctx is done and returns ctx's error.
	// A failed Write terminates the sink: no further items are pushed after an
	// error.
	WriteStream[T any] interface {
		Write(ctx context.Context, item T) error
	}

	// Sink receives the items a pipeline writes. Write may return before its item is delivered;
	// Flush returns once every item written before it is delivered, or with the first delivery
	// error.
	Sink[T any] interface {
		WriteStream[T]
		Flush(ctx context.Context) error
	}

	// Transformer turns one item into the items to write for it. An error drops the item: none of
	// its outputs are written.
	Transformer[In, Out any] interface {
		Transform(ctx context.Context, item In) ([]Out, error)
	}

	ReadStreamFactory[T any] func(closer io.ReadCloser) ReadStream[T]
)
