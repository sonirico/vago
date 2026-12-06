package streams

import "context"

// Write returns a WriteStream that pushes every item through write and returns
// write's error.
func Write[T any](write func(ctx context.Context, item T) error) WriteStream[T] {
	return &writeStream[T]{write: write}
}

type writeStream[T any] struct {
	write func(ctx context.Context, item T) error
}

func (s *writeStream[T]) Write(ctx context.Context, item T) error {
	return s.write(ctx, item)
}
