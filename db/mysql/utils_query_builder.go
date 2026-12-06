package mysql

import (
	"errors"
	"fmt"
	"strings"

	"github.com/sonirico/vago/db"
)

// QueryBuilder builds a SELECT query from select/from/where/order by/limit. Build() returns the
// final statement, or the errors the chain recorded.
type QueryBuilder struct {
	sql        string
	args       []any
	hasWhere   bool
	hasOrderBy bool
	err        error
}

// Select starts a query with the given columns (e.g. []string{"data"} or []string{"id", "name"}).
// No columns is recorded as ErrNoColumns and returned by Build.
func Select(columns []string) *QueryBuilder {
	q := &QueryBuilder{sql: "SELECT " + strings.Join(columns, ", ")}
	if len(columns) == 0 {
		q.fail(ErrNoColumns)
	}
	return q
}

func (q *QueryBuilder) fail(err error) {
	q.err = errors.Join(q.err, err)
}

// From appends FROM and the table (e.g. "my_schema.my_table"). An empty table is recorded as
// ErrNoTable and returned by Build.
func (q *QueryBuilder) From(table string) *QueryBuilder {
	if table == "" {
		q.fail(ErrNoTable)
		return q
	}
	q.sql += " FROM " + table
	return q
}

// Where appends a WHERE condition and binds args. If clause is empty, nothing is added.
// Multiple Where calls are AND-ed together, so each call adds an additional filter.
func (q *QueryBuilder) Where(clause string, args ...any) *QueryBuilder {
	if clause == "" {
		return q
	}
	q.sql += whereKeyword(&q.hasWhere) + clause
	q.args = append(q.args, args...)
	return q
}

// OrderBy appends " ORDER BY " and the given columns plus ASC/DESC. No-op if columns is empty.
// No-ops if called more than once on the same builder.
func (q *QueryBuilder) OrderBy(columns []string, asc bool) *QueryBuilder {
	if len(columns) == 0 || q.hasOrderBy {
		return q
	}
	q.hasOrderBy = true
	q.sql += " ORDER BY " + strings.Join(columns, ", ")
	if asc {
		q.sql += " ASC"
	} else {
		q.sql += " DESC"
	}
	return q
}

// WhereIn appends a "<column> IN (...)" filter binding values, AND-ed with any existing
// WHERE. No values is recorded as ErrNoValues and returned by Build, so a value-set filter with
// no values fails loud rather than emitting an unfiltered full-table scan.
func (q *QueryBuilder) WhereIn(column string, values []any) *QueryBuilder {
	if len(values) == 0 {
		q.fail(ErrNoValues)
		return q
	}
	clause, args := inClause(column, values)
	return q.Where(clause, args...)
}

// Limit appends " LIMIT ?" and binds n. No-op if n <= 0.
func (q *QueryBuilder) Limit(n int) *QueryBuilder {
	if n <= 0 {
		return q
	}
	q.sql += " LIMIT ?"
	q.args = append(q.args, n)
	return q
}

// Build returns the final statement for Querier.QueryContext(ctx, stmt.Query, stmt.Args...), or
// the errors recorded by the chain.
func (q *QueryBuilder) Build() (db.Statement, error) {
	if q.err != nil {
		return db.Statement{}, q.err
	}
	return db.Statement{Query: q.sql, Args: q.args}, nil
}

// DeleteBuilder builds a DELETE query. Build() returns the final statement, or the errors the
// chain recorded.
type DeleteBuilder struct {
	sql      string
	args     []any
	hasWhere bool
	err      error
}

// Delete starts a DELETE from the given table.
func Delete(table string) *DeleteBuilder {
	return &DeleteBuilder{sql: "DELETE FROM " + table}
}

// WhereIn appends a WHERE <column> IN (...) condition and binds values, AND-ed with any existing
// WHERE. No values is recorded as ErrNoValues and returned by Build, since deleting with no
// values is likely a bug.
func (b *DeleteBuilder) WhereIn(column string, values []any) *DeleteBuilder {
	if len(values) == 0 {
		b.err = errors.Join(b.err, ErrNoValues)
		return b
	}
	clause, args := inClause(column, values)
	b.sql += whereKeyword(&b.hasWhere) + clause
	b.args = append(b.args, args...)
	return b
}

// inClause builds a "<column> IN (?,?,...)" fragment and binds values as given.
// Assumes values is non-empty.
func inClause(column string, values []any) (clause string, args []any) {
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(values)), ",")
	return column + " IN (" + placeholders + ")", values
}

// whereKeyword returns " WHERE " for the first condition of a statement and " AND " for the
// following ones, tracking that in hasWhere.
func whereKeyword(hasWhere *bool) string {
	if *hasWhere {
		return " AND "
	}
	*hasWhere = true
	return " WHERE "
}

// Build returns the final statement for Querier.ExecContext(ctx, stmt.Query, stmt.Args...), or
// the errors recorded by the chain.
func (b *DeleteBuilder) Build() (db.Statement, error) {
	if b.err != nil {
		return db.Statement{}, b.err
	}
	return db.Statement{Query: b.sql, Args: b.args}, nil
}

// InsertBuilder builds an INSERT query. Build() returns the final statement, or the error of the
// first problem it finds.
type InsertBuilder struct {
	table      string
	columns    []string
	rows       [][]any // each row is a slice of values in column order
	onConflict OnConflict
}

// Insert starts an INSERT into the given table.
func Insert(table string) *InsertBuilder {
	return &InsertBuilder{table: table}
}

// Columns sets the column list for the insert (e.g. []string{"score", "data"}).
func (b *InsertBuilder) Columns(columns ...string) *InsertBuilder {
	b.columns = columns
	return b
}

// OnConflict sets what the INSERT does with a row whose key already exists.
func (b *InsertBuilder) OnConflict(c OnConflict) *InsertBuilder {
	b.onConflict = c
	return b
}

// Values appends one row of values (same length and order as Columns). A row whose length
// differs from the column count is returned by Build as db.ErrRowShape.
func (b *InsertBuilder) Values(values ...any) *InsertBuilder {
	b.rows = append(b.rows, values)
	return b
}

// JSONArrayFilterClause builds a WHERE fragment that filters rows by values stored in a JSON array column.
// include values are OR-ed with JSON_CONTAINS; exclude values are AND-ed with NOT JSON_CONTAINS.
// Both halves are combined with AND when both are provided.
// Returns ("", nil) when column is empty or both lists are empty/nil.
func JSONArrayFilterClause(column string, include, exclude []string) (clause string, args []any) {
	if column == "" || (len(include) == 0 && len(exclude) == 0) {
		return "", nil
	}
	quoted := "`" + column + "`"
	var parts []string

	if len(include) > 0 {
		exprs := make([]string, len(include))
		for i, v := range include {
			exprs[i] = "JSON_CONTAINS(" + quoted + ", JSON_QUOTE(?), '$')"
			args = append(args, v)
		}
		parts = append(parts, "("+strings.Join(exprs, " OR ")+")")
	}
	if len(exclude) > 0 {
		exprs := make([]string, len(exclude))
		for i, v := range exclude {
			exprs[i] = "NOT JSON_CONTAINS(" + quoted + ", JSON_QUOTE(?), '$')"
			args = append(args, v)
		}
		parts = append(parts, "("+strings.Join(exprs, " AND ")+")")
	}
	return strings.Join(parts, " AND "), args
}

// Build returns "INSERT INTO table (col1, col2, ...) VALUES (?,?,...), (?,?,...)" and flattened args, with the
// verb and suffix of the builder's OnConflict.
// It returns ErrNoTable for an empty table, ErrNoColumns for no columns, db.ErrEmptyBulk for no
// rows, and db.ErrRowShape for a row whose length differs from the column count.
func (b *InsertBuilder) Build() (db.Statement, error) {
	if b.table == "" {
		return db.Statement{}, ErrNoTable
	}
	if len(b.columns) == 0 {
		return db.Statement{}, ErrNoColumns
	}
	if len(b.rows) == 0 {
		return db.Statement{}, db.ErrEmptyBulk
	}
	for i, row := range b.rows {
		if len(row) != len(b.columns) {
			return db.Statement{}, fmt.Errorf("%w: row %d has %d values for %d columns",
				db.ErrRowShape, i, len(row), len(b.columns))
		}
	}
	placeholders := "(" + strings.Repeat("?,", len(b.columns))
	placeholders = placeholders[:len(placeholders)-1] + ")"
	var valueParts []string
	for range b.rows {
		valueParts = append(valueParts, placeholders)
	}
	query := b.onConflict.verb() + b.table + " (" + strings.Join(b.columns, ", ") + ") VALUES " +
		strings.Join(valueParts, ", ") + b.onConflict.suffix(b.columns)
	var args []any
	for _, row := range b.rows {
		args = append(args, row...)
	}
	return db.Statement{Query: query, Args: args}, nil
}
