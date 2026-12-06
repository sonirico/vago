package rp

import (
	"context"
	"fmt"
	"sync"

	"github.com/sonirico/vago/streams"
)

// NewAsyncSink returns the Sink that publishes asynchronously: each Write hands its message to
// producer.PublishAsync and returns without waiting for the delivery, so the producer batches
// messages instead of making one round trip per message. The producer keeps the write order
// within each partition. Flush waits for every buffered message.
//
// The first delivery error sticks: every later Write and Flush returns it, so the Buffer
// commits no offset once a message is lost, and the run stops and replays from its last commit.
func NewAsyncSink(producer Producer) streams.Sink[Msg] {
	return &asyncSink{producer: producer}
}

type asyncSink struct {
	producer Producer

	mu  sync.Mutex
	err error // the first delivery error
}

//nolint:gocritic // signature fixed by the streams.Sink interface
func (s *asyncSink) Write(ctx context.Context, msg Msg) error {
	if err := s.deliveryErr(); err != nil {
		return err
	}
	if err := s.producer.PublishAsync(ctx, msg, s.delivered); err != nil {
		return fmt.Errorf("rp: publish to %q: %w", msg.Topic, err)
	}
	return nil
}

func (s *asyncSink) Flush(ctx context.Context) error {
	if err := s.producer.Flush(ctx); err != nil {
		return fmt.Errorf("rp: flush: %w", err)
	}
	return s.deliveryErr()
}

// delivered is the producer's callback for one message.
//
//nolint:gocritic // signature fixed by the Producer callback type
func (s *asyncSink) delivered(msg Msg, err error) {
	if err == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.err == nil {
		s.err = fmt.Errorf("rp: deliver to %q: %w", msg.Topic, err)
	}
}

func (s *asyncSink) deliveryErr() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.err
}
