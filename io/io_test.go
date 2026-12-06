package io_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	vagoio "github.com/sonirico/vago/io"
)

type testLogger struct {
	errors []string
}

func (l *testLogger) Errorf(format string, args ...any) {
	l.errors = append(l.errors, fmt.Sprintf(format, args...))
}

type testCloser struct {
	err error
}

func (c testCloser) Close() error { return c.err }

func TestClose(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name   string
		closer testCloser
		logged []string
	}

	tests := []testCase{
		{name: "logs nothing when the close succeeds", closer: testCloser{}},
		{
			name:   "logs the failure with the name",
			closer: testCloser{err: errors.New("gone")},
			logged: []string{"close postgres: gone"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			log := &testLogger{}

			vagoio.Close(tc.closer, "postgres", log)

			require.Equal(t, tc.logged, log.errors)
		})
	}
}
