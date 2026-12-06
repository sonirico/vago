package rp

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/sonirico/vago/lol/v2"

	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

type testSchemaResolver struct {
	id  [4]byte
	err error
}

func (r *testSchemaResolver) Resolve(context.Context) ([4]byte, error) {
	return r.id, r.err
}

func newTestSchemaResolver(id [4]byte, err error) *testSchemaResolver {
	return &testSchemaResolver{id: id, err: err}
}

func TestNewProducer_schema_resolver(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name     string
		resolver SchemaResolver
		wantErr  string
	}

	tests := []testCase{
		{
			name:     "nil resolver is accepted",
			resolver: nil,
		},
		{
			name:     "successful resolve is accepted",
			resolver: newTestSchemaResolver(uint32ToSchemaID(42), nil),
		},
		{
			name:     "failed resolve returns error",
			resolver: newTestSchemaResolver([4]byte{}, fmt.Errorf("connection refused")),
			wantErr:  "schema resolver failed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := NewProducer(context.Background(), ProducerConfig{
				Brokers:        []string{"localhost:9092"},
				SchemaResolver: tc.resolver,
			}, lol.NewNoopLogger())

			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			// NewProducer will fail on Ping since there's no real broker,
			// but that's after the schema resolver check.
			if err != nil {
				require.NotContains(t, err.Error(), "schema resolver")
			}
		})
	}
}

func TestNewCompressionCodec(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name    string
		codec   string
		level   int
		wantErr bool
	}

	tests := []testCase{
		{name: "empty defaults to snappy", codec: ""},
		{name: "snappy", codec: "snappy"},
		{name: "lz4", codec: "lz4"},
		{name: "gzip", codec: "gzip"},
		{name: "zstd", codec: "zstd"},
		{name: "none", codec: "none"},
		{name: "lz4 with level", codec: "lz4", level: 4},
		{name: "gzip with level", codec: "gzip", level: 6},
		{name: "zstd with level", codec: "zstd", level: 2},
		{name: "unknown codec", codec: "brotli", wantErr: true},
		{name: "level on snappy", codec: "snappy", level: 1, wantErr: true},
		{name: "level on empty (snappy)", codec: "", level: 1, wantErr: true},
		{name: "level on none", codec: "none", level: 1, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := newCompressionCodec(tc.codec, tc.level)

			if tc.wantErr {
				require.ErrorIs(t, err, ErrConfig)
				return
			}
			require.NoError(t, err)
			// NoCompression's zero codec/level is indistinguishable from
			// kgo.CompressionCodec{}, so only check identity for codecs
			// that carry a nonzero codec type.
			if tc.codec != "none" {
				require.NotEqual(t, kgo.CompressionCodec{}, got)
			}
		})
	}
}

func TestBasicProducer_TryPublishAsync(t *testing.T) {
	t.Parallel()

	t.Run("fails a message the full buffer cannot take without blocking", func(t *testing.T) {
		t.Parallel()
		cli, err := kgo.NewClient(kgo.SeedBrokers("127.0.0.1:1"), kgo.MaxBufferedRecords(1))
		require.NoError(t, err)
		t.Cleanup(cli.Close)
		producer := &BasicProducer{log: lol.NewNoopLogger(), cli: cli}
		msg := Msg{Topic: "topic", Value: []byte("value")}
		require.NoError(t, producer.TryPublishAsync(context.Background(), msg, NoCallback))
		failed := make(chan error, 1)

		err = producer.TryPublishAsync(
			context.Background(),
			msg,
			func(_ Msg, err error) { failed <- err },
		)

		require.NoError(t, err)
		select {
		case err := <-failed:
			require.ErrorIs(t, err, kgo.ErrMaxBuffered)
		case <-time.After(5 * time.Second):
			t.Fatal("TryPublishAsync did not fail the message")
		}
	})
}

func TestBasicProducer_Close(t *testing.T) {
	t.Parallel()

	newTestUnreachableProducer := func(t *testing.T) *BasicProducer {
		t.Helper()
		cli, err := kgo.NewClient(kgo.SeedBrokers("127.0.0.1:1"))
		require.NoError(t, err)
		return &BasicProducer{log: lol.NewNoopLogger(), cli: cli, cfg: ProducerConfig{FlushTimeout: 50 * time.Millisecond}}
	}

	t.Run("returns nil when nothing is buffered", func(t *testing.T) {
		t.Parallel()
		producer := newTestUnreachableProducer(t)

		err := producer.Close()

		require.NoError(t, err)
	})

	t.Run(
		"closes and returns the flush error when the flush outlives the flush timeout",
		func(t *testing.T) {
			t.Parallel()
			producer := newTestUnreachableProducer(t)
			failed := make(chan error, 1)
			msg := Msg{Topic: "topic", Value: []byte("value")}
			require.NoError(
				t,
				producer.PublishAsync(
					context.Background(),
					msg,
					func(_ Msg, err error) { failed <- err },
				),
			)

			err := producer.Close()

			require.ErrorIs(t, err, context.DeadlineExceeded)
			select {
			case err := <-failed:
				require.ErrorIs(
					t,
					err,
					kgo.ErrClientClosed,
					"closing fails the record the flush could not deliver",
				)
			case <-time.After(5 * time.Second):
				t.Fatal("Close did not close the client")
			}
		},
	)
}

func TestNewClient(t *testing.T) {
	t.Parallel()

	t.Run("rejects a config with no brokers", func(t *testing.T) {
		t.Parallel()

		cli, err := NewClient(context.Background(), ProducerConfig{})

		require.ErrorIs(t, err, ErrConfig)
		require.Nil(t, cli)
	})
}

func TestNewProducer_WithClient(t *testing.T) {
	t.Parallel()

	newTestUnreachableClient := func(t *testing.T) *kgo.Client {
		t.Helper()
		cli, err := kgo.NewClient(kgo.SeedBrokers("127.0.0.1:1"))
		require.NoError(t, err)
		t.Cleanup(cli.Close)
		return cli
	}

	t.Run("publishes through the given client without building one", func(t *testing.T) {
		t.Parallel()
		cli := newTestUnreachableClient(t)

		producer, err := NewProducer(context.Background(), ProducerConfig{}, lol.NewNoopLogger(), WithClient(cli))

		require.NoError(t, err)
		require.Same(t, cli, producer.(*BasicProducer).cli)
	})

	t.Run("Close flushes without closing the given client", func(t *testing.T) {
		t.Parallel()
		cli := newTestUnreachableClient(t)
		producer, err := NewProducer(
			context.Background(),
			ProducerConfig{FlushTimeout: 50 * time.Millisecond},
			lol.NewNoopLogger(),
			WithClient(cli),
		)
		require.NoError(t, err)

		closeErr := producer.Close()

		require.NoError(t, closeErr)
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		err = cli.ProduceSync(ctx, &kgo.Record{Topic: "topic", Value: []byte("value")}).FirstErr()
		require.NotErrorIs(t, err, kgo.ErrClientClosed)
	})

	t.Run("Close returns the flush error of a given client", func(t *testing.T) {
		t.Parallel()
		cli := newTestUnreachableClient(t)
		producer, err := NewProducer(
			context.Background(),
			ProducerConfig{FlushTimeout: 50 * time.Millisecond},
			lol.NewNoopLogger(),
			WithClient(cli),
		)
		require.NoError(t, err)
		require.NoError(
			t,
			producer.PublishAsync(context.Background(), Msg{Topic: "topic"}, NoCallback),
		)

		closeErr := producer.Close()

		require.ErrorIs(t, closeErr, context.DeadlineExceeded)
	})
}
