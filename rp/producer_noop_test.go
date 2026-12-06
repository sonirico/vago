package rp

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNoopProducer_PublishAsync(t *testing.T) {
	t.Parallel()

	t.Run("reports the message as delivered", func(t *testing.T) {
		t.Parallel()
		msg := Msg{Topic: "topic", Value: []byte("value")}
		var delivered []Msg

		err := NewNoopProducer().TryPublishAsync(context.Background(), msg, func(m Msg, err error) {
			require.NoError(t, err)
			delivered = append(delivered, m)
		})

		require.NoError(t, err)
		require.Equal(t, []Msg{msg}, delivered)
	})
	t.Run("accepts a nil callback", func(t *testing.T) {
		t.Parallel()

		err := NewNoopProducer().TryPublishAsync(context.Background(), Msg{Topic: "topic"}, nil)

		require.NoError(t, err)
	})
}
