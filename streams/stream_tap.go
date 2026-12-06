package streams

import "context"

// Tap returns a ReadStream that yields every item of src unchanged while
// invoking observe on each one as it is yielded, so a caller can attach a
// side-channel (logging, metrics, a mirrored request) to a relay without the
// relay knowing about it. observe receives the ctx passed to the Next that
// reads the item and never alters the item or the sequence. It is called once
// per item Next advances to, in consumption order, and not on exhaustion or
// failure. When observe returns an error the stream ends at that item: Next
// returns false, Err returns the observe error, and src is not advanced again.
// When observe never fails, the terminal error of src is passed through
// unchanged.
func Tap[T any](src ReadStream[T], observe func(ctx context.Context, item T) error) ReadStream[T] {
	return &tapStream[T]{src: src, observe: observe}
}

type tapStream[T any] struct {
	src     ReadStream[T]
	observe func(ctx context.Context, item T) error
	err     error
}

func (s *tapStream[T]) Next(ctx context.Context) bool {
	if s.err != nil || !s.src.Next(ctx) {
		return false
	}
	if err := s.observe(ctx, s.src.Data()); err != nil {
		s.err = err
		return false
	}
	return true
}

func (s *tapStream[T]) Data() T { return s.src.Data() }

func (s *tapStream[T]) Err() error {
	if s.err != nil {
		return s.err
	}
	return s.src.Err()
}
