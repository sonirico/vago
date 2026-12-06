package streams

import (
	"context"
	"iter"
)

// Iter converts a ReadStream into an iter.Seq. The terminal error is left to
// the stream's Err.
func Iter[T any](ctx context.Context, stream ReadStream[T]) iter.Seq[T] {
	return func(yield func(T) bool) {
		for stream.Next(ctx) {
			if !yield(stream.Data()) {
				return
			}
		}
	}
}

// Iter2 converts a ReadStream into an iter.Seq2, yielding each item with a nil
// error. When the stream ends with a terminal error it is yielded once, at the end,
// with the zero value.
func Iter2[T any](ctx context.Context, stream ReadStream[T]) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for stream.Next(ctx) {
			if !yield(stream.Data(), nil) {
				return
			}
		}
		if err := stream.Err(); err != nil {
			var x T
			yield(x, err)
		}
	}
}

// SeqKeys collects all keys from an iter.Seq2 into another Seq.
func SeqKeys[K, V any](iter iter.Seq2[K, V]) iter.Seq[K] {
	return func(yield func(K) bool) {
		for k := range iter {
			if !yield(k) {
				break
			}
		}
	}
}

// SeqValues collects all values from an iter.Seq2 into another Seq.
func SeqValues[K, V any](iter iter.Seq2[K, V]) iter.Seq[V] {
	return func(yield func(V) bool) {
		for _, v := range iter {
			if !yield(v) {
				break
			}
		}
	}
}
