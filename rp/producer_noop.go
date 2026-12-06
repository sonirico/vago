package rp

import (
	"context"
)

// NoopProducer drops every message, reporting each one as delivered, and never
// fails.
type NoopProducer struct{}

var _ Producer = (*NoopProducer)(nil)

func NewNoopProducer() *NoopProducer {
	return &NoopProducer{}
}

func (p *NoopProducer) Publish(context.Context, Msg) error { return nil }

func (p *NoopProducer) PublishAsync(_ context.Context, msg Msg, fn func(Msg, error)) error {
	if fn != nil {
		fn(msg, nil)
	}
	return nil
}

func (p *NoopProducer) TryPublishAsync(ctx context.Context, msg Msg, fn func(Msg, error)) error {
	return p.PublishAsync(ctx, msg, fn)
}

func (p *NoopProducer) Flush(context.Context) error { return nil }

func (p *NoopProducer) Ping(context.Context) error { return nil }

func (p *NoopProducer) Close() error { return nil }
