package streams

import (
	"context"
	"io"
)

// Chunk creates a new ReadStream that groups items from the inner stream into
// slices of exactly n items; the last slice holds the remainder and can be
// shorter. An n below 1 yields every item as a slice of its own.
func Chunk[T any](inner ReadStream[T], n int) ReadStream[[]T] {
	return Batch(Map(inner, func(_ context.Context, item T) []T { return []T{item} }), n)
}

func ChunkFactory[T any](
	innerFactory ReadStreamFactory[T],
	n int,
) ReadStreamFactory[[]T] {
	return func(rc io.ReadCloser) ReadStream[[]T] {
		return Chunk(innerFactory(rc), n)
	}
}
