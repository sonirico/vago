package streams

import "context"

// MapErr returns a ReadStream that yields the value mapper returns for every
// item of src, in order. When mapper returns an error the stream ends at that
// item: Next returns false, Err returns the mapper error, and src is not
// advanced again. mapper receives the ctx passed to the Next that reads the
// item. When mapper never fails, the terminal error of src is passed
// through unchanged.
func MapErr[T, V any](src ReadStream[T], mapper func(ctx context.Context, item T) (V, error)) ReadStream[V] {
	return &mapErrStream[T, V]{src: src, mapper: mapper}
}

type mapErrStream[T, V any] struct {
	src    ReadStream[T]
	mapper func(ctx context.Context, item T) (V, error)
	cur    V
	err    error
}

func (s *mapErrStream[T, V]) Next(ctx context.Context) bool {
	if s.err != nil || !s.src.Next(ctx) {
		return false
	}
	cur, err := s.mapper(ctx, s.src.Data())
	if err != nil {
		s.err = err
		return false
	}
	s.cur = cur
	return true
}

func (s *mapErrStream[T, V]) Data() V { return s.cur }

func (s *mapErrStream[T, V]) Err() error {
	if s.err != nil {
		return s.err
	}
	return s.src.Err()
}
