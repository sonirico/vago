package streams

import (
	"context"
	"io"
)

type (
	// GroupStream groups consecutive items with the same key into slices.
	// It uses a key extraction function to determine when items should be grouped together.
	GroupStream[T any, K comparable] struct {
		inner      ReadStream[T]
		keyFunc    func(T) K
		buffer     []T
		pending    T
		hasPending bool
		done       bool
	}
)

// Group creates a new stream that groups consecutive items with the same key.
// The keyFunc is used to extract the grouping key from each item (like Python's itemgetter).
// Its terminal error is that of the inner stream.
func Group[T any, K comparable](inner ReadStream[T], keyFunc func(T) K) ReadStream[[]T] {
	return &GroupStream[T, K]{
		inner:   inner,
		keyFunc: keyFunc,
	}
}

func (s *GroupStream[T, K]) Next(ctx context.Context) bool {
	if s.done {
		return false
	}

	var first T

	if s.hasPending {
		first = s.pending
		s.hasPending = false
	} else if s.inner.Next(ctx) {
		first = s.inner.Data()
	} else {
		s.done = true
		return false
	}

	groupKey := s.keyFunc(first)

	// Create a new buffer for each group instead of reusing
	s.buffer = []T{first}

	for s.inner.Next(ctx) {
		item := s.inner.Data()

		if s.keyFunc(item) != groupKey {
			// Different key found, this item belongs to the next group
			s.pending = item
			s.hasPending = true
			return true
		}

		s.buffer = append(s.buffer, item)
	}

	s.done = true

	return true
}

func (s *GroupStream[T, K]) Data() []T {
	return s.buffer
}

func (s *GroupStream[T, K]) Err() error {
	return s.inner.Err()
}

// GroupFactory creates a factory for GroupStream instances.
func GroupFactory[T any, K comparable](
	innerFactory ReadStreamFactory[T],
	keyFunc func(T) K,
) ReadStreamFactory[[]T] {
	return func(rc io.ReadCloser) ReadStream[[]T] {
		return Group(innerFactory(rc), keyFunc)
	}
}

var _ ReadStream[[]any] = new(GroupStream[any, string])
