package rp

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sonirico/vago/streams"
)

type heldDelivery struct {
	msg Msg
	fn  func(Msg, error)
}

// fakeAsyncProducer delivers every message through the callback with deliverErr, or
// holds the deliveries for deliverHeld when hold is set, and fails PublishAsync with
// publishErr and Flush with flushErr.
type fakeAsyncProducer struct {
	Producer
	published  []Msg
	deliverErr error
	publishErr error
	flushErr   error
	flushes    int
	hold       bool
	held       []heldDelivery
}

//nolint:gocritic // signature fixed by the Producer interface
func (p *fakeAsyncProducer) PublishAsync(
	_ context.Context,
	msg Msg,
	fn func(Msg, error),
) error {
	if p.publishErr != nil {
		return p.publishErr
	}
	p.published = append(p.published, msg)
	if p.hold {
		p.held = append(p.held, heldDelivery{msg: msg, fn: fn})
		return nil
	}
	fn(msg, p.deliverErr)
	return nil
}

// deliverHeld delivers the held messages in order, the ith with errs[i].
func (p *fakeAsyncProducer) deliverHeld(errs ...error) {
	for i := range p.held {
		p.held[i].fn(p.held[i].msg, errs[i])
	}
	p.held = nil
}

func (p *fakeAsyncProducer) Flush(context.Context) error {
	p.flushes++
	return p.flushErr
}

func newTestOutMsg(offset int64) Msg {
	return Msg{Topic: "out", Offset: offset}
}

func newTestHeldSink(t *testing.T) (*MemoryProducer, streams.Sink[Msg]) {
	t.Helper()

	producer := NewMemoryProducer()
	producer.HoldCallbacks(true)
	return producer, NewAsyncSink(producer)
}

func TestAsyncSink(t *testing.T) {
	t.Parallel()

	t.Run("Write returns before the delivery", func(t *testing.T) {
		t.Parallel()

		// Arrange
		producer, sink := newTestHeldSink(t)

		// Act
		err1 := sink.Write(t.Context(), newTestOutMsg(1))
		err2 := sink.Write(t.Context(), newTestOutMsg(2))

		// Assert
		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.Equal(t, 2, producer.PendingCallbacks())
	})

	t.Run("Write publishes in write order", func(t *testing.T) {
		t.Parallel()

		// Arrange
		producer, sink := newTestHeldSink(t)

		// Act
		err1 := sink.Write(t.Context(), newTestOutMsg(1))
		err2 := sink.Write(t.Context(), newTestOutMsg(2))

		// Assert
		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.Equal(t, []Msg{newTestOutMsg(1), newTestOutMsg(2)}, producer.Data())
	})

	t.Run(
		"Flush flushes the producer and returns nil when every message is delivered",
		func(t *testing.T) {
			t.Parallel()

			// Arrange
			producer := &fakeAsyncProducer{}
			sink := NewAsyncSink(producer)
			require.NoError(t, sink.Write(t.Context(), newTestOutMsg(0)))

			// Act
			err := sink.Flush(t.Context())

			// Assert
			require.NoError(t, err)
			assert.Equal(t, 1, producer.flushes)
		},
	)

	t.Run("Flush returns a delivery error", func(t *testing.T) {
		t.Parallel()

		// Arrange
		errDeliver := errors.New("delivery failed")
		sink := NewAsyncSink(&fakeAsyncProducer{deliverErr: errDeliver})
		require.NoError(t, sink.Write(t.Context(), newTestOutMsg(0)))

		// Act
		err := sink.Flush(t.Context())

		// Assert
		require.ErrorIs(t, err, errDeliver)
	})

	t.Run("a delivery error sticks", func(t *testing.T) {
		t.Parallel()

		type testCase struct {
			name string
			act  func(context.Context, streams.Sink[Msg]) error
		}
		tests := []testCase{
			{
				name: "later Writes fail and publish nothing",
				act: func(ctx context.Context, sink streams.Sink[Msg]) error {
					return sink.Write(ctx, newTestOutMsg(2))
				},
			},
			{
				name: "Flush returns it",
				act: func(ctx context.Context, sink streams.Sink[Msg]) error {
					return sink.Flush(ctx)
				},
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				// Arrange
				errDeliver := errors.New("delivery failed")
				producer := &fakeAsyncProducer{deliverErr: errDeliver}
				sink := NewAsyncSink(producer)
				require.NoError(t, sink.Write(t.Context(), newTestOutMsg(1)))
				producer.deliverErr = nil

				// Act
				err := tc.act(t.Context(), sink)

				// Assert
				require.ErrorIs(t, err, errDeliver)
				assert.Equal(t, []Msg{newTestOutMsg(1)}, producer.published)
			})
		}
	})

	t.Run("the first delivery error is kept over a later one", func(t *testing.T) {
		t.Parallel()

		// Arrange
		errFirst := errors.New("first delivery failed")
		errSecond := errors.New("second delivery failed")
		producer := &fakeAsyncProducer{hold: true}
		sink := NewAsyncSink(producer)
		require.NoError(t, sink.Write(t.Context(), newTestOutMsg(1)))
		require.NoError(t, sink.Write(t.Context(), newTestOutMsg(2)))
		producer.deliverHeld(errFirst, errSecond)

		// Act
		err := sink.Flush(t.Context())

		// Assert
		require.ErrorIs(t, err, errFirst)
		assert.NotErrorIs(t, err, errSecond)
	})

	t.Run("Write returns the producer's publish error", func(t *testing.T) {
		t.Parallel()

		// Arrange
		errPublish := errors.New("publish failed")
		sink := NewAsyncSink(&fakeAsyncProducer{publishErr: errPublish})

		// Act
		err := sink.Write(t.Context(), newTestOutMsg(0))

		// Assert
		require.ErrorIs(t, err, errPublish)
	})

	t.Run("Flush returns the producer's flush error", func(t *testing.T) {
		t.Parallel()

		// Arrange
		errFlush := errors.New("flush failed")
		sink := NewAsyncSink(&fakeAsyncProducer{flushErr: errFlush})

		// Act
		err := sink.Flush(t.Context())

		// Assert
		require.ErrorIs(t, err, errFlush)
	})

	t.Run(
		"Flush returns the producer's flush error over a stored delivery error",
		func(t *testing.T) {
			t.Parallel()

			// Arrange
			errDeliver := errors.New("delivery failed")
			errFlush := errors.New("flush failed")
			sink := NewAsyncSink(&fakeAsyncProducer{deliverErr: errDeliver, flushErr: errFlush})
			require.NoError(t, sink.Write(t.Context(), newTestOutMsg(0)))

			// Act
			err := sink.Flush(t.Context())

			// Assert
			require.ErrorIs(t, err, errFlush)
			assert.NotErrorIs(t, err, errDeliver)
		},
	)
}
