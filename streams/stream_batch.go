package streams

import "context"

// Batch returns a ReadStream that regroups the slices src yields into slices
// of at least n items.
//
// It accumulates the items of the slices src yields and yields the accumulated
// items once it holds n or more. It never splits an input slice, so a yielded
// slice can hold more than n items. An empty slice from src while items are
// accumulated flushes them: an idle source yields what has been gathered. An
// empty slice from src while nothing is accumulated yields nothing, and Batch
// keeps reading.
//
// When src ends with items accumulated, Batch yields them as a last slice and
// then ends with src's terminal error.
//
// An n below 1 yields every non-empty slice from src as is.
func Batch[T any](src ReadStream[[]T], n int) ReadStream[[]T] {
	return &batchStream[T]{src: src, n: n}
}

type batchStream[T any] struct {
	src     ReadStream[[]T]
	n       int
	pending []T
	data    []T
	done    bool
}

func (s *batchStream[T]) Next(ctx context.Context) bool {
	for !s.done {
		if !s.src.Next(ctx) {
			s.done = true
			break
		}
		items := s.src.Data()
		if len(items) == 0 && len(s.pending) == 0 {
			continue
		}
		s.pending = append(s.pending, items...)
		if len(items) == 0 || len(s.pending) >= s.n {
			return s.yieldPending()
		}
	}
	if len(s.pending) == 0 {
		return false
	}
	return s.yieldPending()
}

func (s *batchStream[T]) yieldPending() bool {
	s.data, s.pending = s.pending, nil
	return true
}

func (s *batchStream[T]) Data() []T { return s.data }

func (s *batchStream[T]) Err() error { return s.src.Err() }
