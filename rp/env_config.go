package rp

import "time"

// EnvConfig is the environment form of one topic's Redpanda settings: topic,
// timeouts and connection. Embed it with an env prefix to
// namespace the env vars per use-case, e.g.:
//
//	GameState *rp.EnvConfig `env:", prefix=GAME_STATE_"`
//
// yields GAME_STATE_RP_TOPIC, GAME_STATE_RP_BROKERS, etc. An EnvConfig that
// names no brokers dials the default brokers its caller passes.
type EnvConfig struct {
	Topic string `env:"RP_TOPIC"`

	// WriteTimeout is the longest one record may wait to be delivered before
	// its publish fails.
	//
	// Default = 5s
	WriteTimeout    time.Duration `env:"RP_WRITE_TIMEOUT, default=5s"`
	FlushTimeout    time.Duration `env:"RP_FLUSH_TIMEOUT, default=10s"`
	ProducerTimeout time.Duration `env:"RP_PRODUCER_TIMEOUT, default=15s"`
	Brokers         []string      `env:"RP_BROKERS, delimiter=, default="`
	TLS             bool          `env:"RP_TLS, default=false"`
	SASLUser        string        `env:"RP_SASL_USER"`
	SASLPass        string        `env:"RP_SASL_PASS"`

	// Compression is the producer batch compression codec: one of
	// "snappy", "lz4", "gzip", "zstd", "none".
	//
	// Default = snappy
	Compression string `env:"RP_COMPRESSION, default=snappy"`

	// CompressionLevel is the codec level for Compression. Only valid
	// for lz4, gzip and zstd; 0 keeps the codec's default level.
	//
	// Default = 0
	CompressionLevel int `env:"RP_COMPRESSION_LEVEL, default=0"`

	// ProducerMaxBytes bounds the uncompressed size of a record batch the
	// producer accepts. 0 keeps franz-go's default of 1000012 bytes.
	//
	// Default = 0
	ProducerMaxBytes int32 `env:"RP_PRODUCER_MAX_BYTES, default=0"`

	// Linger is how long the producer waits for more records to fill a batch
	// before sending it. 0 keeps franz-go's default of 10ms.
	//
	// Default = 0
	Linger time.Duration `env:"RP_LINGER, default=0"`

	// FetchMaxPartitionBytes bounds the bytes a consumer fetches from one
	// partition per request. 0 keeps franz-go's default of 1 MiB.
	//
	// Default = 0
	FetchMaxPartitionBytes int32 `env:"RP_FETCH_MAX_PARTITION_BYTES, default=0"`

	SchemaRegistryURL    string `env:"RP_SCHEMA_REGISTRY_URL"`
	SchemaRegistryKey    string `env:"RP_SCHEMA_REGISTRY_KEY"`
	SchemaRegistrySecret string `env:"RP_SCHEMA_REGISTRY_SECRET"`
}

// ProducerConfig returns the ProducerConfig of c, dialing defaultBrokers when
// c names none. It carries an HTTPSchemaResolver for Topic only when
// SchemaRegistryURL is set.
func (c *EnvConfig) ProducerConfig(defaultBrokers []string, clk clock) ProducerConfig {
	pcfg := ProducerConfig{
		Brokers:               c.brokers(defaultBrokers),
		TLS:                   c.TLS,
		SASLUser:              c.SASLUser,
		SASLPass:              c.SASLPass,
		RecordDeliveryTimeout: c.WriteTimeout,
		FlushTimeout:          c.FlushTimeout,
		Compression:           c.Compression,
		CompressionLevel:      c.CompressionLevel,
		MaxBytes:              c.ProducerMaxBytes,
		Linger:                c.Linger,
	}
	if c.SchemaRegistryURL != "" {
		pcfg.SchemaResolver = NewHTTPSchemaResolver(
			c.SchemaRegistryURL,
			c.SchemaRegistryKey,
			c.SchemaRegistrySecret,
			c.Topic,
			clk,
		)
	}
	return pcfg
}

// ConsumerConfig returns the connection part of a ConsumerConfig for c,
// dialing defaultBrokers when c names none.
func (c *EnvConfig) ConsumerConfig(defaultBrokers []string) ConsumerConfig {
	return ConsumerConfig{
		Brokers:                c.brokers(defaultBrokers),
		TLS:                    c.TLS,
		SASLUser:               c.SASLUser,
		SASLPass:               c.SASLPass,
		FetchMaxPartitionBytes: c.FetchMaxPartitionBytes,
	}
}

func (c *EnvConfig) brokers(defaultBrokers []string) []string {
	if len(c.Brokers) > 0 {
		return c.Brokers
	}
	return defaultBrokers
}
