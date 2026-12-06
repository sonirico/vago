package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"net"

	"errors"
)

var (
	ErrDoesNotExist         = errors.New("does not exist")
	ErrConflict             = errors.New("conflict")
	NoUniqueConstraintError = errors.New(
		"It is mandatory including the PK ot having a unique key ina bulkable")

	// ErrNoopExecutor is returned by every method of NoopExecutor.
	ErrNoopExecutor = errors.New("db: noop executor has no connection")
	// ErrBeginTx wraps the driver's error when DoTx cannot start a transaction.
	ErrBeginTx = errors.New("db: begin tx")
	// ErrCommit wraps the driver's error when DoTx cannot commit.
	ErrCommit = errors.New("db: commit")
	// ErrEmptyBulk is returned by the bulk statement builders when there is nothing to write.
	ErrEmptyBulk = errors.New("db: bulk statement with no rows")
	// ErrRowShape is returned by the bulk statement builders for a row whose columns differ from
	// the first row's, or whose value count differs from its column count.
	ErrRowShape = errors.New("db: bulk row does not match the first row's columns")
)

// ErrIsNoRows returns true if the error is a 'no rows' error from database/sql.
//
// Backend-specific "no rows" sentinels (e.g. pgx.ErrNoRows) are not checked
// here - core db has no driver dependency to check them against. A backend
// package that has its own sentinel provides its own ErrIsNoRows built on
// top of this one; see db/postgres.ErrIsNoRows.
func ErrIsNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

// IsConnectionError reports whether err means the connection to the database failed or was
// lost: a bad connection, or a network error. A context deadline is not one, though it
// satisfies net.Error.
//
// Driver-specific sentinels (e.g. mysql.ErrInvalidConn) are not checked here - core db has no
// driver dependency to check them against. A backend package that has its own sentinel
// provides its own IsConnectionError built on top of this one; see db/mysql.IsConnectionError.
func IsConnectionError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var netErr net.Error
	return errors.Is(err, driver.ErrBadConn) || errors.As(err, &netErr)
}
