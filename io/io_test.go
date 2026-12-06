package io_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	vagoio "github.com/sonirico/vago/io"
	"github.com/sonirico/vago/lol"
)

// testLogger is a logger that keeps the errors it is told, with their name field.
type testLogger struct {
	lol.Logger
	errors []string
}

func (l *testLogger) Error() lol.Event {
	return testEvent{Event: l.Logger.Error(), log: l}
}

type testEvent struct {
	lol.Event
	log *testLogger
}

func (e testEvent) Err(err error) lol.Event {
	e.log.errors = append(e.log.errors, err.Error())
	return e
}

func (e testEvent) Str(key, value string) lol.Event {
	e.log.errors = append(e.log.errors, key+"="+value)
	return e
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
			logged: []string{"gone", "name=postgres"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			log := &testLogger{Logger: lol.NewNoopLogger()}

			vagoio.Close(tc.closer, "postgres", log)

			require.Equal(t, tc.logged, log.errors)
		})
	}
}
