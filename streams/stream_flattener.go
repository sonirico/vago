package streams

import (
	"context"
	"io"
)

// Flatten returns a ReadStream that yields the items of every slice src yields,
// in order, skipping empty slices. Its terminal error is src's.
func Flatten[T any](src ReadStream[[]T]) ReadStream[T] {
	return &flattenStream[T]{src: src}
}

type flattenStream[T any] struct {
	src  ReadStream[[]T]
	cur  []T
	data T
}

func (s *flattenStream[T]) Next(ctx context.Context) bool {
	for len(s.cur) == 0 {
		if !s.src.Next(ctx) {
			return false
		}
		s.cur = s.src.Data()
	}
	s.data = s.cur[0]
	s.cur = s.cur[1:]
	return true
}

func (s *flattenStream[T]) Data() T { return s.data }

func (s *flattenStream[T]) Err() error { return s.src.Err() }

func FlattenFactory[T any](
	inner ReadStreamFactory[[]T],
) ReadStreamFactory[T] {
	return func(readCloser io.ReadCloser) ReadStream[T] {
		return Flatten[T](inner(readCloser))
	}
}
