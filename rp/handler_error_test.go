package rp

import (
	"errors"
	"fmt"
	"testing"
)

func TestHandlerError(t *testing.T) {
	t.Parallel()

	cause := errors.New("boom")

	t.Run("names the record in its message", func(t *testing.T) {
		t.Parallel()

		err := NewHandlerError("events", 3, 42, cause)

		if got, want := err.Error(), "topic: events, partition: 3, offset: 42: boom"; got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("unwraps to the handler's error", func(t *testing.T) {
		t.Parallel()

		err := fmt.Errorf("subscribe: %w", NewHandlerError("events", 3, 42, cause))

		if !errors.Is(err, cause) {
			t.Fatalf("errors.Is(%v, cause) = false", err)
		}
	})
}
