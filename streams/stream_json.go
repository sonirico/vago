package streams

import (
	"context"
	"encoding/json"
	"errors"
	"io"
)

type JSONEachRowStream[T any] struct {
	current T

	r io.ReadCloser

	decoder *json.Decoder

	err error

	done bool
}

// Next decodes the next JSON value. The underlying reader is closed when the
// stream ends: on exhaustion, on an error, or when ctx is done. A caller that
// stops reading early closes the reader it passed in.
func (s *JSONEachRowStream[T]) Next(ctx context.Context) bool {
	if s.done {
		return false
	}

	if err := ctx.Err(); err != nil {
		s.finish(err)
		return false
	}

	if err := s.decoder.Decode(&s.current); err != nil {
		if errors.Is(err, io.EOF) {
			err = nil
		}
		s.finish(err)
		return false
	}

	return true
}

func (s *JSONEachRowStream[T]) finish(err error) {
	s.done = true
	s.err = closeWith(err, s.r)
}

func (s *JSONEachRowStream[T]) Data() T {
	return s.current
}

func (s *JSONEachRowStream[T]) Err() error {
	return s.err
}

// JSON creates a new JSONEachRowStream that reads from the provided io.ReadCloser.
// The stream decodes JSON objects from the input, where each object represents a row.
// This is useful for processing JSON data in a row-oriented manner, such as reading
func JSON[T any](r io.ReadCloser) *JSONEachRowStream[T] {
	return &JSONEachRowStream[T]{
		r:       r,
		decoder: json.NewDecoder(r),
	}
}

var _ ReadStream[any] = new(JSONEachRowStream[any])
