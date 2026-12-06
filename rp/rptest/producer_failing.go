// Package rptest holds rp test doubles shared by the packages that publish
// through an rp.Producer.
package rptest

import (
	"context"
	"sync/atomic"

	"github.com/sonirico/vago/rp"
)

// FailingProducer fails publish calls with err: every call, or only the
// failNth-th one (1-indexed) when failNth is positive. A failed PublishAsync
// returns err synchronously and never runs its callback, like a closed client,
// a full buffer or a pre-publish validation reject. A successful PublishAsync
// runs its callback with a nil error on another goroutine.
type FailingProducer struct {
	err     error
	failNth int64
	calls   atomic.Int64
}

var _ rp.Producer = (*FailingProducer)(nil)

// NewFailingProducer fails every publish call with err.
func NewFailingProducer(err error) *FailingProducer {
	return &FailingProducer{err: err}
}

// NewFailingProducerOnCall fails only the nth publish call (1-indexed) with err.
func NewFailingProducerOnCall(nth int64, err error) *FailingProducer {
	return &FailingProducer{err: err, failNth: nth}
}

//nolint:gocritic // hugeParam: rp.Producer interface signature passes rp.Msg by value
func (p *FailingProducer) Publish(context.Context, rp.Msg) error {
	if p.fails(p.calls.Add(1)) {
		return p.err
	}
	return nil
}

//nolint:gocritic // hugeParam: rp.Producer interface signature passes rp.Msg by value
func (p *FailingProducer) PublishAsync(
	_ context.Context,
	msg rp.Msg,
	fn func(rp.Msg, error),
) error {
	if p.fails(p.calls.Add(1)) {
		return p.err
	}
	if fn != nil {
		go fn(msg, nil)
	}
	return nil
}

//nolint:gocritic // hugeParam: rp.Producer interface signature passes rp.Msg by value
func (p *FailingProducer) TryPublishAsync(
	ctx context.Context,
	msg rp.Msg,
	fn func(rp.Msg, error),
) error {
	return p.PublishAsync(ctx, msg, fn)
}

func (p *FailingProducer) Flush(context.Context) error { return nil }

func (p *FailingProducer) Ping(context.Context) error { return nil }

func (p *FailingProducer) Close() error { return nil }

// Calls returns how many publish calls the producer received.
func (p *FailingProducer) Calls() int64 { return p.calls.Load() }

func (p *FailingProducer) fails(n int64) bool {
	return p.failNth == 0 || n == p.failNth
}
