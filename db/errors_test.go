package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrIsNoRows(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		input  error
		expect bool
	}{
		{"nil", nil, false},
		{"other", errors.New("foo"), false},
		{"sql.ErrNoRows", sql.ErrNoRows, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expect, ErrIsNoRows(tt.input))
		})
	}
}

func ExampleErrIsNoRows() {
	results := []bool{
		ErrIsNoRows(nil),
		ErrIsNoRows(errors.New("foo")),
		ErrIsNoRows(sql.ErrNoRows),
	}
	fmt.Println(results)
	// Output:
	// [false false true]
}

func TestIsConnectionError(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name string
		err  error
		want bool
	}

	tests := []testCase{
		{name: "nil", err: nil, want: false},
		{name: "bad conn", err: driver.ErrBadConn, want: true},
		{name: "wrapped bad conn", err: fmt.Errorf("select: %w", driver.ErrBadConn), want: true},
		{name: "net op error", err: &net.OpError{Op: "dial", Err: errors.New("connection refused")}, want: true},
		{name: "wrapped net op error", err: fmt.Errorf("select: %w", &net.OpError{Op: "read"}), want: true},
		{name: "context deadline", err: context.DeadlineExceeded, want: false},
		{name: "wrapped context deadline", err: fmt.Errorf("select: %w", context.DeadlineExceeded), want: false},
		{name: "unrelated", err: errors.New("syntax error"), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := IsConnectionError(tt.err)

			assert.Equal(t, tt.want, got)
		})
	}
}

func ExampleIsConnectionError() {
	results := []bool{
		IsConnectionError(driver.ErrBadConn),
		IsConnectionError(&net.OpError{Op: "dial"}),
		IsConnectionError(context.DeadlineExceeded),
		IsConnectionError(errors.New("syntax error")),
	}
	fmt.Println(results)
	// Output:
	// [true true false false]
}
