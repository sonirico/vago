package streams

import "context"

// Read returns a ReadStream that yields what next returns, one call per Next.
// Each Next first ends the stream with ctx's error when ctx is done, without
// calling next. An error from next ends the stream: Next returns false, Err
// returns that error, and next is not called again.
func Read[T any](next func(ctx context.Context) (T, error)) ReadStream[T] {
	return &readStream[T]{next: next}
}

type readStream[T any] struct {
	next func(ctx context.Context) (T, error)
	data T
	err  error
}

func (s *readStream[T]) Next(ctx context.Context) bool {
	if s.err != nil {
		return false
	}
	if err := ctx.Err(); err != nil {
		s.err = err
		return false
	}
	data, err := s.next(ctx)
	if err != nil {
		s.err = err
		return false
	}
	s.data = data
	return true
}

func (s *readStream[T]) Data() T { return s.data }

func (s *readStream[T]) Err() error { return s.err }
