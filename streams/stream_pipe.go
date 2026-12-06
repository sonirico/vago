package streams

import "context"

// Pipe pulls src into dst one item at a time; nothing in a lazy chain runs
// until Pipe reads it. It returns dst's first error, or src's terminal error.
func Pipe[T any](ctx context.Context, src ReadStream[T], dst WriteStream[T]) error {
	for src.Next(ctx) {
		if err := dst.Write(ctx, src.Data()); err != nil {
			return err
		}
	}

	return src.Err()
}
