package rp

import (
	"context"
	"testing"

	"github.com/sonirico/vago/lol/v2"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
)

func TestBasicConsumer_PollBatch(t *testing.T) {
	t.Parallel()

	t.Run("ClosedConsumer_ReturnsErrConsumerClosed", func(t *testing.T) {
		t.Parallel()

		c := &BasicConsumer{log: lol.NewNoopLogger(), closed: true}

		_, err := c.PollBatch(context.Background())

		require.Error(t, err)
		assert.ErrorIs(t, err, ErrConsumerClosed)
	})
}

func TestBasicConsumerToMsgs(t *testing.T) {
	t.Parallel()

	t.Run("carries the record offset", func(t *testing.T) {
		t.Parallel()
		c := &BasicConsumer{log: lol.NewNoopLogger()}

		msgs := c.toMsgs([]*kgo.Record{{Topic: "t", Partition: 3, Offset: 42}})

		require.Len(t, msgs, 1)
		require.Equal(t, int64(42), msgs[0].Offset)
	})
}

type fakeRebalanceListener struct {
	revoked map[string][]int32
	lost    map[string][]int32
}

func (f *fakeRebalanceListener) OnRevoked(revoked map[string][]int32) map[string]map[int32]int64 {
	f.revoked = revoked
	return map[string]map[int32]int64{}
}

func (f *fakeRebalanceListener) OnLost(lost map[string][]int32) {
	f.lost = lost
}

func newTestUnreachableConsumer(t *testing.T, cfg ConsumerConfig) *BasicConsumer {
	t.Helper()
	cli, err := kgo.NewClient(kgo.SeedBrokers("127.0.0.1:1"), kgo.ConsumeTopics("t"))
	require.NoError(t, err)
	t.Cleanup(cli.Close)
	return &BasicConsumer{log: lol.NewNoopLogger(), client: cli, cfg: cfg}
}

func TestBasicConsumerOffsets(t *testing.T) {
	t.Parallel()

	t.Run("PollUncommitted with a cancelled context returns no messages", func(t *testing.T) {
		t.Parallel()

		c := newTestUnreachableConsumer(t, ConsumerConfig{})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		msgs, err := c.PollUncommitted(ctx)

		require.NoError(t, err)
		assert.Empty(t, msgs)
	})

	t.Run("PollUncommitted on a closed client returns ErrConsumerClosed", func(t *testing.T) {
		t.Parallel()

		c := newTestUnreachableConsumer(t, ConsumerConfig{})
		c.client.Close()

		_, err := c.PollUncommitted(context.Background())

		assert.ErrorIs(t, err, ErrConsumerClosed)
	})

	t.Run("commitOffsets surfaces the client's commit error", func(t *testing.T) {
		t.Parallel()

		c := newTestUnreachableConsumer(t, ConsumerConfig{DisableAutoCommit: true})

		err := c.commitOffsets(context.Background(), map[string]map[int32]int64{"t": {0: 1}})

		require.ErrorContains(t, err, "commit offsets")
	})

	t.Run("commitOffsets rejects auto-commit", func(t *testing.T) {
		t.Parallel()

		c := &BasicConsumer{log: lol.NewNoopLogger(), cfg: ConsumerConfig{}}

		err := c.commitOffsets(context.Background(), map[string]map[int32]int64{"t": {0: 1}})

		assert.ErrorIs(t, err, ErrAutoCommitEnabled)
	})

	t.Run("PollUncommitted on a closed consumer returns ErrConsumerClosed", func(t *testing.T) {
		t.Parallel()

		c := &BasicConsumer{log: lol.NewNoopLogger(), closed: true}

		_, err := c.PollUncommitted(context.Background())

		assert.ErrorIs(t, err, ErrConsumerClosed)
	})

	t.Run("CommitOffsets rejects auto-commit", func(t *testing.T) {
		t.Parallel()

		c := &BasicConsumer{log: lol.NewNoopLogger(), cfg: ConsumerConfig{}}

		err := c.CommitOffsets(context.Background(), map[string]map[int32]int64{"t": {0: 1}})

		assert.ErrorIs(t, err, ErrAutoCommitEnabled)
	})

	t.Run("commitOffsets with no offsets is a no-op", func(t *testing.T) {
		t.Parallel()

		c := &BasicConsumer{log: lol.NewNoopLogger(), cfg: ConsumerConfig{DisableAutoCommit: true}}

		err := c.commitOffsets(context.Background(), map[string]map[int32]int64{})

		assert.NoError(t, err)
	})
}

func TestBasicConsumerRebalance(t *testing.T) {
	t.Parallel()

	partitions := map[string][]int32{"t": {0, 1}}

	t.Run("handleRevoked without listener is a no-op", func(t *testing.T) {
		t.Parallel()

		c := &BasicConsumer{log: lol.NewNoopLogger()}

		assert.NotPanics(t, func() { c.handleRevoked(context.Background(), partitions) })
	})

	t.Run("handleRevoked passes the revoked partitions to the listener", func(t *testing.T) {
		t.Parallel()

		l := &fakeRebalanceListener{}
		c := &BasicConsumer{log: lol.NewNoopLogger(), cfg: ConsumerConfig{DisableAutoCommit: true, Rebalance: l}}

		c.handleRevoked(context.Background(), partitions)

		assert.Equal(t, partitions, l.revoked)
	})

	t.Run("handleRevoked survives a failing offset commit", func(t *testing.T) {
		t.Parallel()

		l := &fakeRebalanceListener{}
		c := &BasicConsumer{log: lol.NewNoopLogger(), cfg: ConsumerConfig{Rebalance: l}}

		c.handleRevoked(context.Background(), partitions)

		assert.Equal(t, partitions, l.revoked)
	})

	t.Run("handleLost without listener is a no-op", func(t *testing.T) {
		t.Parallel()

		c := &BasicConsumer{log: lol.NewNoopLogger()}

		assert.NotPanics(t, func() { c.handleLost(partitions) })
	})

	t.Run("handleLost passes the lost partitions to the listener", func(t *testing.T) {
		t.Parallel()

		l := &fakeRebalanceListener{}
		c := &BasicConsumer{log: lol.NewNoopLogger(), cfg: ConsumerConfig{Rebalance: l}}

		c.handleLost(partitions)

		assert.Equal(t, partitions, l.lost)
	})
}

func TestNewConsumer(t *testing.T) {
	t.Parallel()

	t.Run("without topics returns ErrTopicsRequired", func(t *testing.T) {
		t.Parallel()

		_, err := NewConsumer(lol.NewNoopLogger(), ConsumerConfig{}, nil)

		assert.ErrorIs(t, err, ErrTopicsRequired)
	})
}
