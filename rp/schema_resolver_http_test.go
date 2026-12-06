package rp

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func newTestHTTPSchemaResolver(url, topic string) *HTTPSchemaResolver {
	return &HTTPSchemaResolver{
		URL:    url,
		Key:    "test-key",
		Secret: "test-secret",
		Topic:  topic,
	}
}

func TestHTTPSchemaResolver(t *testing.T) {
	t.Parallel()

	t.Run("responses", func(t *testing.T) {
		t.Parallel()

		type testCase struct {
			name       string
			schemaID   int
			statusCode int
			body       string
			wantErr    string
			wantID     [4]byte
		}

		tests := []testCase{
			{
				name:     "resolves schema ID from registry",
				schemaID: 42,
				wantID:   uint32ToSchemaID(42),
			},
			{
				name:     "resolves large schema ID",
				schemaID: 100_123,
				wantID:   uint32ToSchemaID(100_123),
			},
			{
				name:       "returns error on persistent 500",
				statusCode: http.StatusInternalServerError,
				wantErr:    "schema registry retries exhausted",
			},
			{
				name:       "returns error on 404",
				statusCode: http.StatusNotFound,
				wantErr:    "schema registry retries exhausted",
			},
			{
				name:       "returns error on malformed JSON",
				statusCode: http.StatusOK,
				body:       `not json`,
				wantErr:    "invalid character",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				srv := newTestSchemaServer(t, tc.statusCode, tc.schemaID, tc.body)
				t.Cleanup(srv.Close)

				resolver := newTestHTTPSchemaResolver(srv.URL, "test-topic")

				id, err := resolver.Resolve(context.Background())

				if tc.wantErr != "" {
					require.ErrorContains(t, err, tc.wantErr)
					return
				}
				require.NoError(t, err)
				require.Equal(t, tc.wantID, id)
			})
		}
	})

	t.Run("sends basic auth", func(t *testing.T) {
		t.Parallel()

		var gotUser, gotPass string
		var gotAuth bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotUser, gotPass, gotAuth = r.BasicAuth()
			writeTestBody(t, w, `{"id": 1}`)
		}))
		t.Cleanup(srv.Close)

		resolver := newTestHTTPSchemaResolver(srv.URL, "my-topic")
		resolver.Key = "my-api-key"
		resolver.Secret = "my-api-secret"

		_, err := resolver.Resolve(context.Background())

		require.NoError(t, err)
		require.True(t, gotAuth)
		require.Equal(t, "my-api-key", gotUser)
		require.Equal(t, "my-api-secret", gotPass)
	})

	t.Run("sends no auth when key is empty", func(t *testing.T) {
		t.Parallel()

		var gotAuth bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAuth = r.Header.Get("Authorization") != ""
			writeTestBody(t, w, `{"id": 1}`)
		}))
		t.Cleanup(srv.Close)

		resolver := newTestHTTPSchemaResolver(srv.URL, "my-topic")
		resolver.Key = ""
		resolver.Secret = ""

		_, err := resolver.Resolve(context.Background())

		require.NoError(t, err)
		require.False(t, gotAuth)
	})

	t.Run("requests the latest version of the topic value subject", func(t *testing.T) {
		t.Parallel()

		var gotPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			writeTestBody(t, w, `{"id": 1}`)
		}))
		t.Cleanup(srv.Close)

		resolver := newTestHTTPSchemaResolver(
			srv.URL,
			"chesscom.ceac.v1.game_state_generated_advstats_backfill",
		)

		_, err := resolver.Resolve(context.Background())

		require.NoError(t, err)
		require.Equal(
			t,
			"/subjects/chesscom.ceac.v1.game_state_generated_advstats_backfill-value/versions/latest",
			gotPath,
		)
	})

	t.Run("retries a transient failure", func(t *testing.T) {
		t.Parallel()

		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if attempts.Add(1) < 3 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			writeTestBody(t, w, `{"id": 99}`)
		}))
		t.Cleanup(srv.Close)

		resolver := newTestHTTPSchemaResolver(srv.URL, "test-topic")

		id, err := resolver.Resolve(context.Background())

		require.NoError(t, err)
		require.Equal(t, uint32ToSchemaID(99), id)
		require.Equal(t, int32(3), attempts.Load())
	})

	t.Run("stops on a cancelled context", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			writeTestBody(t, w, `{"id": 1}`)
		}))
		t.Cleanup(srv.Close)

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		resolver := newTestHTTPSchemaResolver(srv.URL, "test-topic")

		_, err := resolver.Resolve(ctx)

		require.ErrorIs(t, err, context.Canceled)
	})
}

func newTestSchemaServer(t *testing.T, statusCode, schemaID int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if statusCode != 0 && statusCode != http.StatusOK {
			w.WriteHeader(statusCode)
			return
		}
		if body != "" {
			writeTestBody(t, w, body)
			return
		}
		writeTestBody(t, w, fmt.Sprintf(`{"id": %d}`, schemaID))
	}))
}

func uint32ToSchemaID(v uint32) [4]byte {
	var id [4]byte
	binary.BigEndian.PutUint32(id[:], v)
	return id
}

// writeTestBody writes body as the test server's response, failing t when the write fails.
func writeTestBody(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	if _, err := fmt.Fprint(w, body); err != nil {
		t.Errorf("write response: %v", err)
	}
}
