package mysql

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
)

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
		{name: "invalid conn", err: mysql.ErrInvalidConn, want: true},
		{name: "wrapped invalid conn", err: fmt.Errorf("select: %w", mysql.ErrInvalidConn), want: true},
		{name: "net op error", err: &net.OpError{Op: "dial", Err: errors.New("connection refused")}, want: true},
		{name: "wrapped net op error", err: fmt.Errorf("select: %w", &net.OpError{Op: "read"}), want: true},
		{name: "context deadline", err: context.DeadlineExceeded, want: false},
		{name: "wrapped context deadline", err: fmt.Errorf("select: %w", context.DeadlineExceeded), want: false},
		{name: "unrelated", err: errors.New("syntax error"), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := IsConnectionError(tc.err)

			assert.Equal(t, tc.want, got)
		})
	}
}
