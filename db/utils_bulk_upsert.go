package db

import (
	"fmt"
	"strings"

	"github.com/sonirico/vago/slices"
)

// BulkUpsertSQL returns the SQL statement and arguments for a bulk upsert (insert or update on conflict).
//
// It returns ErrEmptyBulk for no rows, and ErrRowShape for a row whose columns differ from the
// first row's, or whose value count differs from its column count.
func BulkUpsertSQL(
	rows UpsertableRanger,
	tableName string,
	updateOnConflict bool,
) (Statement, error) {
	if rows.Len() < 1 {
		return Statement{}, ErrEmptyBulk
	}

	var (
		row             = rows.Get(0)
		pk              = row.PK()
		uniqueKeys      = row.UniqueKeys()
		includePK       = row.IncludePKOnUpsert()
		cols            = row.Cols()
		upsertColsCount = len(cols)
		insertCols      = make([]string, 0, upsertColsCount)

		valuePlaceholders = make([]string, 0, rows.Len())
		args              = make([]any, 0, rows.Len()*upsertColsCount)
		onUpdateCols      = make([]string, 0, rows.Len())
		onConflictStmt    = "DO NOTHING"

		cursor       = 0
		placeholders string
	)

	if len(uniqueKeys) == 0 && !includePK {
		// Return error wraping NoUniqueConstraintError
		return Statement{}, fmt.Errorf("failed to create bulk upser for %s %w",
			tableName, NoUniqueConstraintError)
	}

	if len(uniqueKeys) == 0 {
		uniqueKeys = append(uniqueKeys, pk...)
	} else if !includePK {
		upsertColsCount -= len(pk)
	}

	tpl := createTemplate(upsertColsCount)

	for i := 0; i < rows.Len(); i++ {
		upsertable := rows.Get(i)
		if err := checkRowShape(cols, upsertable, i); err != nil {
			return Statement{}, err
		}

		placeholders, cursor = interpolateTemplate(tpl, upsertColsCount, cursor)
		valuePlaceholders = append(valuePlaceholders, placeholders)
		args = append(args, upsertable.Row()...)
	}

	slices.Range(cols, func(col string, _ int) bool {
		if slices.Includes(pk, col) && !includePK {
			return false
		}
		if updateOnConflict {
			onUpdateCols = append(onUpdateCols, fmt.Sprintf("%s = EXCLUDED.%s", col, col))
		}

		insertCols = append(insertCols, col)

		return true
	})

	if updateOnConflict {
		onConflictStmt = fmt.Sprintf(`
			DO UPDATE SET
			%s`,
			strings.Join(onUpdateCols, ","),
		)
	}

	query := fmt.Sprintf(`
		INSERT INTO %s
		(%s)
		VALUES
		%s
		ON CONFLICT (%s) %s
		RETURNING %s
		`,
		tableName,
		strings.Join(insertCols, ","),
		strings.Join(valuePlaceholders, ","),
		strings.Join(uniqueKeys, ","),
		onConflictStmt,
		strings.Join(cols, ","),
	)
	return Statement{Query: query, Args: args}, nil
}

// BulkUpsert executes a bulk upsert (insert or update on conflict) operation on the database.
func BulkUpsert(
	ctx Context, rows UpsertableRanger, tableName string,
	updateOnConflict bool,
) (Rows, error) {
	stmt, err := BulkUpsertSQL(rows, tableName, updateOnConflict)
	if err != nil {
		return nil, err
	}

	return ctx.Querier().QueryContext(ctx, stmt.Query, stmt.Args...)
}
