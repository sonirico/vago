package streams

import "context"

// DBRows is an interface that abstracts database rows operations.
// It's compatible with sql.Rows and pgx.Rows among others.
type DBRows interface {
	Next() bool
	Scan(dest ...any) error
	Close() error
	Err() error
}

// DBStream provides a ReadStream implementation for database rows.
// It wraps DBRows and provides a generic interface for streaming database results.
//
// The DBStream closes the underlying rows when the stream ends: on exhaustion,
// on a scan error, or when ctx is done. Rows that end because the query failed
// between two rows end the stream with that error. A caller that stops reading early
// closes the rows itself.
type DBStream[T any] struct {
	rows    DBRows
	scanFn  func(DBRows, *T) error
	current *T
	err     error
	done    bool
}

var _ ReadStream[any] = new(DBStream[any])

// Next advances the stream to the next row and scans it into the current value.
// It returns true if there was a next row, false if there are no more rows or an error occurred.
// The underlying rows are closed when Next returns false; a Close error becomes
// the stream's error unless one is already set.
func (s *DBStream[T]) Next(ctx context.Context) bool {
	if s.done {
		return false
	}

	if err := ctx.Err(); err != nil {
		s.finish(err)
		return false
	}

	if !s.rows.Next() {
		s.finish(s.rows.Err())
		return false
	}

	current := new(T)
	if err := s.scanFn(s.rows, current); err != nil {
		s.finish(err)
		return false
	}
	s.current = current

	return true
}

func (s *DBStream[T]) finish(err error) {
	s.done = true
	s.err = closeWith(err, s.rows)
}

// Data returns the current row data.
// This should only be called after Next() returns true.
func (s *DBStream[T]) Data() T {
	if s.current == nil {
		var x T
		return x
	}
	return *s.current
}

// Err returns the terminal error: a scan error, the error of the rows, the
// context's error, or the error of closing the rows.
func (s *DBStream[T]) Err() error {
	return s.err
}

// DB creates a new DBStream that wraps the given DBRows.
// The scanFn function is called for each row to scan the data into the target type.
//
// Example:
//
//	stream := DB(rows, func(rows DBRows, user *User) error {
//		return rows.Scan(&user.ID, &user.Name)
//	})
func DB[T any](rows DBRows, scanFn func(DBRows, *T) error) *DBStream[T] {
	return &DBStream[T]{
		rows:   rows,
		scanFn: scanFn,
	}
}
