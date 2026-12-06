package http_test

import (
	"context"
	nethttp "net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	vagohttp "github.com/sonirico/vago/http"
	"github.com/sonirico/vago/lol"
)

const receiveTimeout = 5 * time.Second

// testLogger is a logger that says nothing and hands over the address Serve logs.
type testLogger struct {
	lol.Logger
	addrs chan string
}

func newTestLogger() *testLogger {
	return &testLogger{Logger: lol.NewNoopLogger(), addrs: make(chan string, 1)}
}

func (l *testLogger) Info() lol.Event {
	return testEvent{Event: l.Logger.Info(), addrs: l.addrs}
}

type testEvent struct {
	lol.Event
	addrs chan string
}

func (e testEvent) Str(key, value string) lol.Event {
	if key == "addr" {
		e.addrs <- value
	}
	return e
}

type testServing struct {
	addr   string
	cancel context.CancelFunc
	served chan error
}

// newTestServing serves on a free port and returns once the server listens.
func newTestServing(t *testing.T) testServing {
	t.Helper()
	log := newTestLogger()
	srv := &nethttp.Server{Addr: "127.0.0.1:0"}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	served := make(chan error, 1)
	go func() { served <- vagohttp.Serve(ctx, srv, log) }()
	return testServing{addr: receive(t, log.addrs), cancel: cancel, served: served}
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v := <-ch:
		return v
	case <-time.After(receiveTimeout):
		require.FailNow(t, "timed out waiting on the channel")
	}
	var zero T
	return zero
}

func TestServe(t *testing.T) {
	t.Parallel()

	t.Run("answers requests on the address it logs", func(t *testing.T) {
		t.Parallel()
		serving := newTestServing(t)

		res, err := nethttp.Get("http://" + serving.addr)

		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, nethttp.StatusNotFound, res.StatusCode)
	})

	t.Run("returns nil once the context ends", func(t *testing.T) {
		t.Parallel()
		serving := newTestServing(t)

		serving.cancel()

		require.NoError(t, receive(t, serving.served))
	})

	t.Run("returns the error of an address it cannot listen on", func(t *testing.T) {
		t.Parallel()
		srv := &nethttp.Server{Addr: "not an address"}

		err := vagohttp.Serve(t.Context(), srv, newTestLogger())

		require.ErrorContains(t, err, "listen")
	})
}
