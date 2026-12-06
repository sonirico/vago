package rp

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

// startOffsetOf builds a kgo.Client from opts and returns the start offset
// franz-go resolves for a partition with no committed offset.
func startOffsetOf(t *testing.T, opts []kgo.Opt) kgo.Offset {
	t.Helper()

	cl, err := kgo.NewClient(opts...)
	require.NoError(t, err)
	defer cl.Close()

	return cl.OptValue(kgo.ConsumeStartOffset).(kgo.Offset)
}

// fetchMaxPartitionBytesOf builds a kgo.Client from opts and returns its
// per-partition fetch size.
func fetchMaxPartitionBytesOf(t *testing.T, opts []kgo.Opt) int32 {
	t.Helper()

	cl, err := kgo.NewClient(opts...)
	require.NoError(t, err)
	defer cl.Close()

	return cl.OptValue(kgo.FetchMaxPartitionBytes).(int32)
}

// franzGoDefaultFetchMaxPartitionBytes returns the per-partition fetch size of
// a client built without the option.
func franzGoDefaultFetchMaxPartitionBytes(t *testing.T) int32 {
	t.Helper()

	return fetchMaxPartitionBytesOf(t, []kgo.Opt{kgo.SeedBrokers("localhost:9092")})
}

func TestConsumerOpts_StartOffset(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cfg  ConsumerConfig
		want kgo.Offset
	}{
		{
			name: "DefaultsToEarliest",
			cfg:  ConsumerConfig{Brokers: []string{"localhost:9092"}, ConsumerGroup: "g"},
			want: kgo.NewOffset().AtStart(),
		},
		{
			name: "StartAtEnd_StartsAtLatest",
			cfg: ConsumerConfig{
				Brokers:       []string{"localhost:9092"},
				ConsumerGroup: "g",
				StartAtEnd:    true,
			},
			want: kgo.NewOffset().AtEnd(),
		},
		{
			name: "SeekFromEnd_TakesPrecedenceOverStartAtEnd",
			cfg: ConsumerConfig{
				Brokers:       []string{"localhost:9092"},
				ConsumerGroup: "g",
				SeekFromEnd:   5,
				StartAtEnd:    true,
			},
			want: kgo.NewOffset().AtEnd().Relative(-5),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			opts := consumerOpts(tt.cfg, []string{"t"})

			got := startOffsetOf(t, opts)

			require.Equal(t, tt.want.String(), got.String())
		})
	}
}

func TestConsumerOpts_FetchMaxPartitionBytes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		bytes int32
		want  func(t *testing.T) int32
	}{
		{
			name:  "Unset_KeepsFranzGoDefault",
			bytes: 0,
			want:  franzGoDefaultFetchMaxPartitionBytes,
		},
		{
			name:  "Negative_KeepsFranzGoDefault",
			bytes: -1,
			want:  franzGoDefaultFetchMaxPartitionBytes,
		},
		{
			name:  "Positive_SetsFetchMaxPartitionBytes",
			bytes: 8 << 20,
			want:  func(*testing.T) int32 { return 8 << 20 },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := ConsumerConfig{
				Brokers:                []string{"localhost:9092"},
				ConsumerGroup:          "g",
				FetchMaxPartitionBytes: tt.bytes,
			}

			opts := consumerOpts(cfg, []string{"t"})

			require.Equal(t, tt.want(t), fetchMaxPartitionBytesOf(t, opts))
		})
	}
}
