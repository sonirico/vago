package streams

import "context"

// ChannelWriter returns a WriteStream that sends each item into ch. A blocked
// Write fails with ctx's error once ctx is done. Closing ch is the caller's job.
func ChannelWriter[T any](ch chan<- T) WriteStream[T] {
	return &channelWriter[T]{ch: ch}
}

type channelWriter[T any] struct {
	ch chan<- T
}

func (w *channelWriter[T]) Write(ctx context.Context, item T) error {
	select {
	case w.ch <- item:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
