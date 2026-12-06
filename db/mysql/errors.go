package mysql

import (
	"errors"

	"github.com/go-sql-driver/mysql"

	"github.com/sonirico/vago/db"
)

var (
	// ErrNoColumns is returned by Build for a SELECT or an INSERT with no columns.
	ErrNoColumns = errors.New("mysql: statement with no columns")
	// ErrNoTable is returned by Build for a SELECT with an empty FROM table, or an INSERT with an
	// empty table.
	ErrNoTable = errors.New("mysql: statement with no table")
	// ErrNoValues is returned by Build for a WhereIn with no values, so that a value-set filter
	// with no values fails loud instead of emitting an unfiltered scan or delete.
	ErrNoValues = errors.New("mysql: where-in with no values")
)

// IsConnectionError reports whether err means the connection to the database failed or was
// lost: db.IsConnectionError, or the driver's invalid connection error.
func IsConnectionError(err error) bool {
	return db.IsConnectionError(err) || errors.Is(err, mysql.ErrInvalidConn)
}
