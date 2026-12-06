package http_test

import (
	"context"
	"fmt"
	nethttp "net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	vagohttp "github.com/sonirico/vago/http"
)

const receiveTimeout = 5 * time.Second

type testLogger struct {
	infos chan string
}

func newTestLogger() *testLogger {
	return &testLogger{infos: make(chan string, 1)}
}

func (l *testLogger) Infof(format string, args ...any) {
	l.infos <- fmt.Sprintf(format, args...)
}

func (l *testLogger) Errorf(string, ...any) {}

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
	addr := strings.TrimPrefix(receive(t, log.infos), "serving on ")
	return testServing{addr: addr, cancel: cancel, served: served}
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
