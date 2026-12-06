package rptest

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/sonirico/vago/rp"
)

var errTestPublish = errors.New("publish failed")

func TestFailingProducer(t *testing.T) {
	t.Parallel()

	msg := rp.Msg{Topic: "topic", Value: []byte("value")}

	t.Run("fails every call", func(t *testing.T) {
		t.Parallel()
		p := NewFailingProducer(errTestPublish)

		first := p.Publish(context.Background(), msg)
		second := p.PublishAsync(context.Background(), msg, rp.NoCallback)

		require.ErrorIs(t, first, errTestPublish)
		require.ErrorIs(t, second, errTestPublish)
		require.Equal(t, int64(2), p.Calls())
	})

	t.Run("fails only the nth call", func(t *testing.T) {
		t.Parallel()
		p := NewFailingProducerOnCall(2, errTestPublish)

		first := p.Publish(context.Background(), msg)
		second := p.Publish(context.Background(), msg)
		third := p.Publish(context.Background(), msg)

		require.NoError(t, first)
		require.ErrorIs(t, second, errTestPublish)
		require.NoError(t, third)
	})

	t.Run("runs the callback of a successful async publish with no error", func(t *testing.T) {
		t.Parallel()
		p := NewFailingProducerOnCall(2, errTestPublish)
		delivered := make(chan error, 1)

		err := p.TryPublishAsync(
			context.Background(),
			msg,
			func(_ rp.Msg, err error) { delivered <- err },
		)

		require.NoError(t, err)
		require.NoError(t, <-delivered)
	})
}
