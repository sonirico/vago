// Package rp provides a Redpanda/Kafka client using franz-go.
package rp

import (
	"context"
	"errors"
	"time"
)

var (
	ErrConfig                 = errors.New("missing required config")
	ErrLoggerRequired         = errors.New("logger is required")
	ErrConsumerClosed         = errors.New("consumer is closed")
	ErrConsumerAlreadyCreated = errors.New("consumer is already created")
	ErrTopicsRequired         = errors.New("topics are required for consuming")
	ErrPingFailed             = errors.New("ping failed")
	ErrAutoCommitEnabled      = errors.New("rp: auto-commit enabled")
)

// Header is a Kafka record header. Producer-side Headers on Msg are merged
// with any auto-injected headers (e.g. trace context) at publish time.
type Header struct {
	Key   string
	Value []byte
}

// Msg represents a message to be published to or consumed from Redpanda/Kafka.
type Msg struct {
	Topic     string
	Key       []byte
	Value     []byte
	Headers   []Header
	Ts        time.Time
	Partition int32
	// Offset is the consumed record's offset in its partition. Ignored on publish.
	Offset int64
}

// Producer defines the interface for publishing messages to Redpanda/Kafka.
type Producer interface {
	Publish(ctx context.Context, msg Msg) error
	PublishAsync(ctx context.Context, msg Msg, fn func(Msg, error)) error
	// TryPublishAsync is PublishAsync, except that when the producer buffer is
	// full it fails msg through fn at once instead of blocking.
	TryPublishAsync(ctx context.Context, msg Msg, fn func(Msg, error)) error
	Flush(ctx context.Context) error
	Ping(ctx context.Context) error
	// Close flushes the buffered messages within the producer flush timeout, then
	// closes the producer. It closes even when the flush fails, and returns the
	// flush error.
	Close() error
}

// Consumer defines the interface for consuming messages from Redpanda/Kafka.
type Consumer interface {
	Subscribe(ctx context.Context, h ConsumerHandler) error
	Ping(ctx context.Context) error
	Close()
}

// ConsumerHandler is a callback function for processing consumed messages.
type ConsumerHandler func(ctx context.Context, m Msg) error

// NoCallback is a no-op callback for async publishing.
var NoCallback = func(Msg, error) {}
