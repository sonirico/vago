package streams

import "context"

// Collect consumes the stream to completion and returns every item it yielded,
// in consumption order. An empty stream yields nil.
//
// Collect reports no error of its own: the stream's terminal error, including a
// cancellation that stopped it early, surfaces through Err.
func Collect[T any](ctx context.Context, s ReadStream[T]) []T {
	var items []T
	for s.Next(ctx) {
		items = append(items, s.Data())
	}
	return items
}
