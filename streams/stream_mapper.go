package streams

import (
	"context"
	"io"
)

// Map returns a ReadStream that yields mapper(ctx, item) for every item of src,
// in order. mapper runs once per item, inside Next, and receives the ctx passed
// to that Next, so reading Data repeatedly never re-invokes it. The terminal
// error of src is passed through unchanged.
func Map[T, V any](src ReadStream[T], mapper func(ctx context.Context, item T) V) ReadStream[V] {
	return &mapStream[T, V]{src: src, mapper: mapper}
}

type mapStream[T, V any] struct {
	src    ReadStream[T]
	mapper func(ctx context.Context, item T) V
	cur    V
}

func (s *mapStream[T, V]) Next(ctx context.Context) bool {
	if !s.src.Next(ctx) {
		return false
	}
	s.cur = s.mapper(ctx, s.src.Data())
	return true
}

func (s *mapStream[T, V]) Data() V { return s.cur }

func (s *mapStream[T, V]) Err() error { return s.src.Err() }

func MapFactory[T, V any](
	inner ReadStreamFactory[T],
	mapper func(ctx context.Context, item T) V,
) ReadStreamFactory[V] {
	return func(readCloser io.ReadCloser) ReadStream[V] {
		return Map[T, V](inner(readCloser), mapper)
	}
}
