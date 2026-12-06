package rp

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeFailingProducer struct {
	Producer
	err error
}

func (p *fakeFailingProducer) Publish(context.Context, Msg) error { return p.err }

type ctxKey struct{}

type fakeCtxRecordingProducer struct {
	Producer
	got context.Context
}

//nolint:gocritic // signature fixed by the Producer interface
func (p *fakeCtxRecordingProducer) Publish(ctx context.Context, _ Msg) error {
	p.got = ctx
	return nil
}

func TestSyncSink(t *testing.T) {
	t.Parallel()

	t.Run("publishes in write order", func(t *testing.T) {
		t.Parallel()

		// Arrange
		producer := NewMemoryProducer()
		sink := NewSyncSink(producer)

		// Act
		err1 := sink.Write(t.Context(), Msg{Topic: "out", Offset: 1})
		err2 := sink.Write(t.Context(), Msg{Topic: "out", Offset: 2})

		// Assert
		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.Equal(
			t,
			[]Msg{{Topic: "out", Offset: 1}, {Topic: "out", Offset: 2}},
			producer.Data(),
		)
	})

	t.Run("returns the producer's error", func(t *testing.T) {
		t.Parallel()

		// Arrange
		errPublish := errors.New("publish failed")
		sink := NewSyncSink(&fakeFailingProducer{err: errPublish})

		// Act
		err := sink.Write(t.Context(), Msg{Topic: "out"})

		// Assert
		require.ErrorIs(t, err, errPublish)
	})

	t.Run("publishes with the Write's context", func(t *testing.T) {
		t.Parallel()

		// Arrange
		producer := &fakeCtxRecordingProducer{}
		sink := NewSyncSink(producer)
		ctx := context.WithValue(t.Context(), ctxKey{}, "marker")

		// Act
		require.NoError(t, sink.Write(ctx, Msg{Topic: "out"}))

		// Assert
		assert.Equal(t, "marker", producer.got.Value(ctxKey{}))
	})

	t.Run("Flush returns nil: every Write already waited for its delivery", func(t *testing.T) {
		t.Parallel()

		// Arrange
		sink := NewSyncSink(NewMemoryProducer())

		// Act
		err := sink.Flush(t.Context())

		// Assert
		require.NoError(t, err)
	})
}
