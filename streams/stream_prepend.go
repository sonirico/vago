package streams

import "context"

// Prepend returns a ReadStream that yields head first and then every item of
// tail, so a consumer that has already pulled an item off a stream can hand
// downstream code a single stream carrying the full sequence.
func Prepend[T any](head T, tail ReadStream[T]) ReadStream[T] {
	return &prependStream[T]{head: head, tail: tail}
}

type prependStream[T any] struct {
	head     T
	tail     ReadStream[T]
	headSent bool
	data     T
	err      error
}

func (s *prependStream[T]) Next(ctx context.Context) bool {
	if s.err != nil {
		return false
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		s.err = ctxErr
		return false
	}
	if !s.headSent {
		s.headSent = true
		s.data = s.head
		return true
	}
	if !s.tail.Next(ctx) {
		return false
	}
	s.data = s.tail.Data()
	return true
}

func (s *prependStream[T]) Data() T { return s.data }

func (s *prependStream[T]) Err() error {
	if s.err != nil {
		return s.err
	}
	return s.tail.Err()
}
