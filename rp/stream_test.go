package rp

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sonirico/vago/streams"
)

const testBound = time.Minute

func newTestMsg(partition int32, offset int64) Msg {
	return Msg{Topic: "in", Partition: partition, Offset: offset}
}

type fakePoll struct {
	batches   [][]Msg
	err       error
	calls     int
	hadBound  bool
	boundLeft time.Duration
	onPoll    func()
}

func (f *fakePoll) PollUncommitted(ctx context.Context) ([]Msg, error) {
	f.calls++
	if f.onPoll != nil {
		f.onPoll()
	}
	if deadline, ok := ctx.Deadline(); ok {
		f.hadBound = true
		f.boundLeft = time.Until(deadline)
	}
	if f.calls > len(f.batches) {
		return nil, f.err
	}
	return f.batches[f.calls-1], nil
}

func TestNewStream(t *testing.T) {
	t.Parallel()

	errPoll := errors.New("poll failed")

	t.Run("yields each batch, an empty one included", func(t *testing.T) {
		t.Parallel()

		// Arrange
		f := &fakePoll{batches: [][]Msg{{newTestMsg(0, 1)}, nil}, err: errPoll}
		s := NewStream(f, WithPollBound(testBound))

		// Act
		got := streams.Collect(t.Context(), s)

		// Assert
		assert.Equal(t, [][]Msg{{newTestMsg(0, 1)}, nil}, got)
	})

	t.Run("polls without a bound when none is set", func(t *testing.T) {
		t.Parallel()

		// Arrange
		f := &fakePoll{batches: [][]Msg{{newTestMsg(0, 1)}}, err: errPoll}
		s := NewStream(f)

		// Act
		streams.Collect(t.Context(), s)

		// Assert
		assert.False(t, f.hadBound)
	})

	t.Run("ends with the context error when the poll returns after cancellation", func(t *testing.T) {
		t.Parallel()

		// Arrange
		ctx, cancel := context.WithCancel(t.Context())
		f := &fakePoll{batches: [][]Msg{nil}, onPoll: cancel}
		s := NewStream(f)

		// Act
		got := streams.Collect(ctx, s)

		// Assert
		assert.Empty(t, got)
		require.ErrorIs(t, s.Err(), context.Canceled)
	})

	t.Run("polls under the bound", func(t *testing.T) {
		t.Parallel()

		// Arrange
		f := &fakePoll{batches: [][]Msg{{newTestMsg(0, 1)}, nil}, err: errPoll}
		s := NewStream(f, WithPollBound(testBound))

		// Act
		streams.Collect(t.Context(), s)

		// Assert
		assert.True(t, f.hadBound)
		assert.LessOrEqual(t, f.boundLeft, testBound)
	})

	t.Run("stops with the poll error", func(t *testing.T) {
		t.Parallel()

		// Arrange
		f := &fakePoll{err: errPoll}
		s := NewStream(f, WithPollBound(testBound))

		// Act
		got := streams.Collect(t.Context(), s)

		// Assert
		assert.Empty(t, got)
		require.ErrorIs(t, s.Err(), errPoll)
	})

	t.Run("Next after the poll error returns false without polling again", func(t *testing.T) {
		t.Parallel()

		// Arrange
		f := &fakePoll{err: errPoll}
		s := NewStream(f, WithPollBound(testBound))
		require.False(t, s.Next(t.Context()))

		// Act
		again := s.Next(t.Context())

		// Assert
		assert.False(t, again)
		assert.Equal(t, 1, f.calls)
	})

	t.Run("stops on cancellation without polling", func(t *testing.T) {
		t.Parallel()

		// Arrange
		f := &fakePoll{}
		s := NewStream(f, WithPollBound(testBound))
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		// Act
		got := streams.Collect(ctx, s)

		// Assert
		assert.Empty(t, got)
		require.ErrorIs(t, s.Err(), context.Canceled)
		assert.Zero(t, f.calls)
	})
}
