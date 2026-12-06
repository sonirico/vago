package streams

import "context"

// MemSink is a WriteStream that keeps every item written to it in memory, the
// write-side counterpart of Collect. It is the sink to write to when the items
// themselves are what matters rather than where they land: a buffer, or a
// stand-in for a real sink under test.
//
// MemSink is not safe for concurrent use.
type MemSink[T any] struct {
	items    []T
	writeErr error
}

// NewMemSink returns a sink that accepts every item written to it. Use FailWith
// to have it reject writes instead.
func NewMemSink[T any]() *MemSink[T] {
	return &MemSink[T]{}
}

// FailWith makes every Write fail with err and keep nothing, modelling a sink
// whose destination has gone away.
func (s *MemSink[T]) FailWith(err error) *MemSink[T] {
	s.writeErr = err
	return s
}

func (s *MemSink[T]) Write(_ context.Context, item T) error {
	if s.writeErr != nil {
		return s.writeErr
	}
	s.items = append(s.items, item)
	return nil
}

// Items returns every item written, in write order. A sink nothing reached
// yields nil.
func (s *MemSink[T]) Items() []T { return s.items }
