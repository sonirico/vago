package streams

import (
	"context"
	"io"
)

// Filter creates a new ReadStream that filters elements from the inner stream
// using the provided predicate function. Only elements that satisfy the predicate
// (return true) will be included in the resulting stream.
//
// This is useful for creating data processing pipelines where you need to exclude
// certain elements based on custom criteria.
func Filter[T any](inner ReadStream[T], predicate func(ctx context.Context, item T) bool) ReadStream[T] {
	return FilterMap(inner, func(ctx context.Context, item T) (T, bool) {
		return item, predicate(ctx, item)
	})
}

func FilterFactory[T any](
	inner ReadStreamFactory[T],
	predicate func(ctx context.Context, item T) bool,
) ReadStreamFactory[T] {
	return func(readCloser io.ReadCloser) ReadStream[T] {
		return Filter[T](inner(readCloser), predicate)
	}
}
