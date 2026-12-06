package streams

import "context"

// MemStream is a ReadStream over items already held in memory, the read-side
// counterpart of MemSink. It is the source to read from when the sequence is
// fixed and at hand: a literal sequence feeding a pipeline, or a stand-in for a
// real source under test.
//
// MemStream is not safe for concurrent use.
type MemStream[T any] struct {
	items []T
	err   error

	idx       int
	data      T
	exhausted bool
	ctxErr    error
}

// NewMemStream returns a stream that yields items in order and then reports
// exhaustion. Use FailWith to have it end by failing instead.
func NewMemStream[T any](items ...T) *MemStream[T] {
	return &MemStream[T]{items: items}
}

// FailWith makes the stream surface err through Err once it runs out of items,
// modelling a source that ends by failing rather than by cleanly exhausting.
func (s *MemStream[T]) FailWith(err error) *MemStream[T] {
	s.err = err
	return s
}

func (s *MemStream[T]) Next(ctx context.Context) bool {
	if s.ctxErr != nil {
		return false
	}
	if err := ctx.Err(); err != nil {
		s.ctxErr = err
		return false
	}
	if s.idx >= len(s.items) {
		s.exhausted = true
		return false
	}
	s.data = s.items[s.idx]
	s.idx++
	return true
}

func (s *MemStream[T]) Data() T { return s.data }

// Err reports the terminal error: the cancellation that stopped the stream, or
// the FailWith error once every item has been yielded. A stream still mid-
// sequence has not terminated and reports nothing.
func (s *MemStream[T]) Err() error {
	if s.ctxErr != nil {
		return s.ctxErr
	}
	if s.exhausted {
		return s.err
	}
	return nil
}
