package rp

import (
	"context"
	"time"

	"github.com/sonirico/vago/streams"
)

// uncommittedPoller is satisfied by *BasicConsumer.
type uncommittedPoller interface {
	PollUncommitted(ctx context.Context) ([]Msg, error)
}

// StreamOption configures NewStream.
type StreamOption func(*stream)

// WithPollBound makes each poll run under a timeout of bound, so an idle topic
// yields an empty batch every bound and Admit still commits idle partitions.
func WithPollBound(bound time.Duration) StreamOption {
	return func(s *stream) { s.bound = bound }
}

// NewStream returns a source of batches: each Next polls the consumer once with
// PollUncommitted. Without WithPollBound a poll blocks until records arrive or
// ctx is done. The stream ends with ctx's error once ctx is done, even when the
// poll itself returned without an error.
func NewStream(consumer uncommittedPoller, opts ...StreamOption) streams.ReadStream[[]Msg] {
	s := &stream{consumer: consumer}
	for _, opt := range opts {
		opt(s)
	}
	return streams.Read(s.poll)
}

type stream struct {
	consumer uncommittedPoller
	bound    time.Duration
}

func (s *stream) poll(ctx context.Context) ([]Msg, error) {
	pollCtx := ctx
	if s.bound > 0 {
		var cancel context.CancelFunc
		pollCtx, cancel = context.WithTimeout(ctx, s.bound)
		defer cancel()
	}
	batch, err := s.consumer.PollUncommitted(pollCtx)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return batch, nil
}
