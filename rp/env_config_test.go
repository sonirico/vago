package rp

import (
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var testDefaultBrokers = []string{"default:9092"}

type fakeNoSleep struct{}

func (fakeNoSleep) Sleep(time.Duration) {}

func TestEnvConfig(t *testing.T) {
	t.Parallel()

	type brokersTestCase struct {
		name      string
		brokers   []string
		brokersOf func(c *EnvConfig) []string
		want      []string
	}

	producerBrokers := func(c *EnvConfig) []string {
		return c.ProducerConfig(testDefaultBrokers, fakeNoSleep{}).Brokers
	}
	consumerBrokers := func(c *EnvConfig) []string {
		return c.ConsumerConfig(testDefaultBrokers).Brokers
	}
	brokersTests := []brokersTestCase{
		{
			name:      "ProducerConfig dials the default brokers when it names none",
			brokersOf: producerBrokers,
			want:      testDefaultBrokers,
		},
		{
			name:      "ProducerConfig dials its own brokers when it names some",
			brokers:   []string{"own:9092"},
			brokersOf: producerBrokers,
			want:      []string{"own:9092"},
		},
		{
			name:      "ConsumerConfig dials the default brokers when it names none",
			brokersOf: consumerBrokers,
			want:      testDefaultBrokers,
		},
		{
			name:      "ConsumerConfig dials its own brokers when it names some",
			brokers:   []string{"own:9092"},
			brokersOf: consumerBrokers,
			want:      []string{"own:9092"},
		},
	}
	for _, tc := range brokersTests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			c := &EnvConfig{Brokers: tc.brokers}

			// Act
			got := tc.brokersOf(c)

			// Assert
			assert.Equal(t, tc.want, got)
		})
	}

	type schemaResolverTestCase struct {
		name string
		cfg  *EnvConfig
		want SchemaResolver
	}

	schemaResolverTests := []schemaResolverTestCase{
		{
			name: "ProducerConfig has no schema resolver without a registry URL",
			cfg:  &EnvConfig{Topic: "t"},
		},
		{
			name: "ProducerConfig resolves the schema of its topic with a registry URL",
			cfg: &EnvConfig{
				Topic:                "t",
				SchemaRegistryURL:    "http://registry",
				SchemaRegistryKey:    "k",
				SchemaRegistrySecret: "s",
			},
			want: &HTTPSchemaResolver{
				URL:    "http://registry",
				Key:    "k",
				Secret: "s",
				Topic:  "t",
				Clock:  fakeNoSleep{},
			},
		},
	}
	for _, tc := range schemaResolverTests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Act
			pcfg := tc.cfg.ProducerConfig(testDefaultBrokers, fakeNoSleep{})

			// Assert
			assert.Equal(t, tc.want, pcfg.SchemaResolver)
		})
	}

	t.Run("ProducerConfig carries the producer settings", func(t *testing.T) {
		t.Parallel()

		// Arrange
		c := &EnvConfig{
			TLS:              true,
			SASLUser:         "u",
			SASLPass:         "p",
			WriteTimeout:     2 * time.Second,
			FlushTimeout:     time.Second,
			Compression:      "zstd",
			CompressionLevel: 3,
			ProducerMaxBytes: 7,
			Linger:           5 * time.Second,
		}

		// Act
		pcfg := c.ProducerConfig(testDefaultBrokers, fakeNoSleep{})

		// Assert
		assert.Equal(
			t,
			ProducerConfig{
				Brokers:               testDefaultBrokers,
				TLS:                   true,
				SASLUser:              "u",
				SASLPass:              "p",
				RecordDeliveryTimeout: 2 * time.Second,
				FlushTimeout:          time.Second,
				Compression:           "zstd",
				CompressionLevel:      3,
				MaxBytes:              7,
				Linger:                5 * time.Second,
			},
			pcfg,
		)
	})

	t.Run("Linger is read from RP_LINGER and defaults to 0", func(t *testing.T) {
		t.Parallel()

		// Act
		field, ok := reflect.TypeFor[EnvConfig]().FieldByName("Linger")

		// Assert
		assert.True(t, ok)
		assert.Equal(t, reflect.TypeFor[time.Duration](), field.Type)
		assert.Equal(t, "RP_LINGER, default=0", field.Tag.Get("env"))
	})

	t.Run("ConsumerConfig carries the connection settings", func(t *testing.T) {
		t.Parallel()

		// Arrange
		c := &EnvConfig{TLS: true, SASLUser: "u", SASLPass: "p", FetchMaxPartitionBytes: 7}

		// Act
		ccfg := c.ConsumerConfig(testDefaultBrokers)

		// Assert
		assert.Equal(
			t,
			ConsumerConfig{
				Brokers:                testDefaultBrokers,
				TLS:                    true,
				SASLUser:               "u",
				SASLPass:               "p",
				FetchMaxPartitionBytes: 7,
			},
			ccfg,
		)
	})
}
