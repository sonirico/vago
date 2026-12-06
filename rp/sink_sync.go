package rp

import (
	"context"
	"fmt"

	"github.com/sonirico/vago/streams"
)

// NewSyncSink returns the Sink that publishes synchronously: one producer.Publish per Write with the Write's context, which
// returns once the message is delivered, so write order is publish order and Flush has nothing to
// wait for.
func NewSyncSink(producer Producer) streams.Sink[Msg] {
	return &syncSink{producer: producer}
}

type syncSink struct {
	producer Producer
}

//nolint:gocritic // signature fixed by the streams.Sink interface
func (s *syncSink) Write(ctx context.Context, msg Msg) error {
	if err := s.producer.Publish(ctx, msg); err != nil {
		return fmt.Errorf("rp: publish to %q: %w", msg.Topic, err)
	}
	return nil
}

// Flush returns nil: every Write already waited for its delivery.
func (s *syncSink) Flush(context.Context) error {
	return nil
}
