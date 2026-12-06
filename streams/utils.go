package streams

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"slices"
)

// Consume reads all items from a ReadStream and returns them as a slice along
// with the stream's terminal error.
func Consume[T any](ctx context.Context, stream ReadStream[T]) ([]T, error) {
	items := Collect(ctx, stream)

	return items, stream.Err()
}

// WriteAll writes all items from a slice to a WriteStream.
func WriteAll[T any](ctx context.Context, stream WriteStream[T], items []T) error {
	return WriteSeq(ctx, stream, slices.Values(items))
}

// WriteSeq writes all items from an iter.Seq to a WriteStream.
func WriteSeq[T any](ctx context.Context, stream WriteStream[T], items iter.Seq[T]) error {
	for v := range items {
		if err := stream.Write(ctx, v); err != nil {
			return fmt.Errorf("write error: %w", err)
		}
	}

	return nil
}

// WriteSeqKeys writes all keys from an iter.Seq2 to a WriteStream.
func WriteSeqKeys[K, V any](
	ctx context.Context,
	stream WriteStream[K],
	items iter.Seq2[K, V],
) error {
	return WriteSeq(ctx, stream, SeqKeys(items))
}

// WriteSeqValues writes all values from an iter.Seq2 to a WriteStream.
func WriteSeqValues[K, V any](
	ctx context.Context,
	stream WriteStream[V],
	items iter.Seq2[K, V],
) error {
	return WriteSeq(ctx, stream, SeqValues(items))
}

// Multicast copies all items from a ReadStream to multiple WriteStreams. The
// first write error wins; otherwise it returns the terminal error of src.
func Multicast[T any](
	ctx context.Context,
	src ReadStream[T],
	destinations ...WriteStream[T],
) error {
	if len(destinations) == 0 {
		return nil
	}

	for src.Next(ctx) {
		data := src.Data()
		for i, dst := range destinations {
			if err := dst.Write(ctx, data); err != nil {
				return fmt.Errorf("write error to destination %d: %w", i, err)
			}
		}
	}

	return src.Err()
}

// closeWith closes c and joins its error to err, returning err itself when the
// close succeeds.
func closeWith(err error, c io.Closer) error {
	closeErr := c.Close()
	if closeErr == nil {
		return err
	}
	return errors.Join(err, closeErr)
}
