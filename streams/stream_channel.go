package streams

import "context"

// Channel returns a ReadStream over ch, exhausted when ch closes. Each reader
// goroutine holds its own Channel over the same ch; ChannelWriter is its dual.
func Channel[T any](ch <-chan T) ReadStream[T] {
	return &channelStream[T]{ch: ch}
}

type channelStream[T any] struct {
	ch   <-chan T
	data T
	err  error
}

func (s *channelStream[T]) Next(ctx context.Context) bool {
	if s.err != nil {
		return false
	}
	select {
	case item, ok := <-s.ch:
		if !ok {
			return false
		}
		s.data = item
		return true
	case <-ctx.Done():
		s.err = ctx.Err()
		return false
	}
}

func (s *channelStream[T]) Data() T { return s.data }

func (s *channelStream[T]) Err() error { return s.err }
