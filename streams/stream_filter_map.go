package streams

import (
	"context"

	"github.com/sonirico/vago/fp"
)

// FilterMap returns a ReadStream that yields mapper's value for every item of
// src that mapper accepts, in order, skipping the items it rejects. mapper
// receives the ctx passed to the Next that reads the item. The terminal error
// of src is passed through unchanged.
func FilterMap[T, V any](src ReadStream[T], mapper func(ctx context.Context, item T) (V, bool)) ReadStream[V] {
	return &filterMapStream[T, V]{src: src, mapper: mapper}
}

type filterMapStream[T, V any] struct {
	src    ReadStream[T]
	mapper func(ctx context.Context, item T) (V, bool)
	cur    V
}

func (s *filterMapStream[T, V]) Next(ctx context.Context) bool {
	for s.src.Next(ctx) {
		if cur, ok := s.mapper(ctx, s.src.Data()); ok {
			s.cur = cur
			return true
		}
	}
	return false
}

func (s *filterMapStream[T, V]) Data() V { return s.cur }

func (s *filterMapStream[T, V]) Err() error { return s.src.Err() }

// FilterMapOpt creates a new ReadStream that filters elements from the inner stream
// using the provided predicate function that returns an Option type. Only elements
// that return Some from the predicate will be included in the resulting stream.
func FilterMapOpt[T, R any](
	inner ReadStream[T],
	predicate func(ctx context.Context, item T) fp.Option[R],
) ReadStream[R] {
	return FilterMap(inner, func(ctx context.Context, item T) (R, bool) {
		return predicate(ctx, item).Unwrap()
	})
}
