package clickhouse

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"errors"

	"github.com/sonirico/vago/lol"
)

var (
	ErrReceivedFromServer = errors.New("error received from server")
)

type ClickhouseHttp struct {
	log    lol.Logger
	url    *url.URL
	client *http.Client
}

// NewClickHouseHttp creates a new ClickhouseHttp client for the given address and HTTP client.
func NewClickHouseHttp(log lol.Logger, addr string, clientHttp *http.Client) *ClickhouseHttp {
	u, err := url.Parse(addr)
	if err != nil {
		panic(fmt.Sprintf("failed to parse url for ch http %q: %v", addr, err))
	}

	cli := &ClickhouseHttp{
		log:    log,
		url:    u,
		client: clientHttp,
	}

	return cli
}

// Query executes a SQL query against ClickHouse over HTTP and returns the response body as an io.ReadCloser.
func (r *ClickhouseHttp) Query(ctx context.Context, query string) (res io.ReadCloser, err error) {
	r.log.Debug().Msg(query)

	bodyReader := strings.NewReader(query)

	return r.request(ctx, http.MethodPost, "", bodyReader, http.StatusOK)
}

// Ping checks the health of the ClickHouse HTTP endpoint.
func (r *ClickhouseHttp) Ping(ctx context.Context) error {
	_, err := r.request(ctx, http.MethodGet, "/ping", nil, http.StatusOK)
	return err
}

// request performs an HTTP request to the ClickHouse server and returns the response body if the status code matches expectedStatusCode.
func (r *ClickhouseHttp) request(
	ctx context.Context,
	method string,
	path string,
	bodyReader io.Reader,
	expectedStatusCode int,
) (res io.ReadCloser, err error) {
	uri := r.url.ResolveReference(&url.URL{Path: path}).String()

	req, err := http.NewRequestWithContext(ctx, method, uri, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error requesting %s: %w", uri, err)
	}

	if resp.StatusCode != expectedStatusCode {
		defer func() { _ = resp.Body.Close() }()

		msg, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("error reading response body: %w", err)
		}

		return nil, fmt.Errorf(
			"unexpected status code %d, expected %d: %s",
			resp.StatusCode,
			expectedStatusCode,
			msg,
		)
	}

	// resp.Body is intentionally left open here: it is handed to the caller
	// as the returned io.ReadCloser, which owns closing it.
	return resp.Body, nil
}
