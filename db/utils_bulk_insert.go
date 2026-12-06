package db

import (
	"fmt"
	"strings"
)

// BulkInsert saves to database the given rows by employing INSERT INTO statements.
func BulkInsert(
	ctx Context, rows BulkableRanger, tableName string,
) (Rows, error) {
	stmt, err := BulkInsertSQL(rows, tableName)
	if err != nil {
		return nil, err
	}
	return ctx.Querier().QueryContext(ctx, stmt.Query, stmt.Args...)
}

// BulkInsertSQL returns the SQL statement and arguments for a bulk insert. It returns
// ErrEmptyBulk for no rows, and ErrRowShape for a row whose columns differ from the first row's,
// or whose value count differs from its column count.
func BulkInsertSQL(rows BulkableRanger, tableName string) (Statement, error) {
	if rows.Len() < 1 {
		return Statement{}, ErrEmptyBulk
	}

	cols := rows.Get(0).Cols()
	colCount := len(cols)

	valuePlaceholders := make([]string, 0, rows.Len())
	args := make([]any, 0, rows.Len()*colCount)

	cursor := 0
	placeholders := ""
	tpl := createTemplate(colCount)

	for i := 0; i < rows.Len(); i++ {
		bulkable := rows.Get(i)
		if err := checkRowShape(cols, bulkable, i); err != nil {
			return Statement{}, err
		}

		placeholders, cursor = interpolateTemplate(tpl, colCount, cursor)
		valuePlaceholders = append(valuePlaceholders, placeholders)
		args = append(args, bulkable.Row()...)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s
		(%s)
		VALUES
		%s`,
		tableName,
		strings.Join(cols, ","),
		strings.Join(valuePlaceholders, ","),
	)
	return Statement{Query: query, Args: args}, nil
}
