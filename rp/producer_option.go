package rp

import "github.com/twmb/franz-go/pkg/kgo"

// ProducerOption configures a BasicProducer built by NewProducer.
type ProducerOption func(*BasicProducer)

// WithClient makes the producer publish through cli instead of a client of its own. The
// client settings of the ProducerConfig are then unused, and Close flushes the producer
// without closing cli: its owner closes it.
func WithClient(cli *kgo.Client) ProducerOption {
	return func(p *BasicProducer) {
		p.cli = cli
		p.borrowed = true
	}
}
