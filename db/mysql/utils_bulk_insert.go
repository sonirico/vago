package mysql

import (
	"fmt"
	"slices"

	"github.com/sonirico/vago/db"
)

// BulkInsertSQL builds one multi-row INSERT into tableName that resolves a repeated key by
// onConflict, taking the column list from the first row. It returns db.ErrEmptyBulk for no rows,
// ErrUnknownOnConflict for OnConflictUnspecified, and db.ErrRowShape for a row whose columns
// differ from the first row's, or whose value count differs from its column count.
func BulkInsertSQL(
	rows db.BulkableRanger, tableName string, onConflict OnConflict,
) (db.Statement, error) {
	if rows.Len() == 0 {
		return db.Statement{}, db.ErrEmptyBulk
	}
	if !onConflict.valid() {
		return db.Statement{}, fmt.Errorf("%w: %d", ErrUnknownOnConflict, onConflict)
	}
	cols := rows.Get(0).Cols()
	b := Insert(tableName).Columns(cols...).OnConflict(onConflict)
	for i := 0; i < rows.Len(); i++ {
		r := rows.Get(i)
		vals := r.Row()
		if !slices.Equal(r.Cols(), cols) || len(vals) != len(cols) {
			return db.Statement{}, fmt.Errorf("%w: row %d", db.ErrRowShape, i)
		}
		b.Values(vals...)
	}
	return b.Build()
}
