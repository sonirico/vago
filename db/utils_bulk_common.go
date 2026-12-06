package db

import (
	"fmt"
	"slices"
	"strings"
)

type (
	// Statement is a SQL query with its bound args, ready for ExecContext or QueryContext.
	Statement struct {
		Query string
		Args  []any
	}

	Bulkable interface {
		Cols() []string
		Row() []any
	}

	// Upsertable is a Bulkable that also tells which keys decide a conflict.
	Upsertable interface {
		Bulkable
		PK() []string
		UniqueKeys() []string
		IncludePKOnUpsert() bool
	}

	BulkableRanger interface {
		Get(int) Bulkable
		Len() int
		Range(func(bulkable Bulkable))
	}

	UpsertableRanger interface {
		Get(int) Upsertable
		Len() int
		Range(func(upsertable Upsertable))
	}

	BulkRanger[T Bulkable] []T

	UpsertRanger[T Upsertable] []T
)

func (d UpsertRanger[T]) Len() int {
	return len(d)
}

func (d UpsertRanger[T]) Get(i int) Upsertable {
	return d[i]
}

func (d UpsertRanger[T]) Range(fn func(item Upsertable)) {
	for _, m := range d {
		fn(m)
	}
}

func (d BulkRanger[T]) Len() int {
	return len(d)
}

func (d BulkRanger[T]) Get(i int) Bulkable {
	return d[i]
}

func (d BulkRanger[T]) Range(fn func(item Bulkable)) {
	for _, m := range d {
		fn(m)
	}
}

func createTemplate(count int) string {
	arr := make([]string, count)
	for i := 0; i < count; i++ {
		arr[i] = "$%d"
	}
	return fmt.Sprintf("(%s)", strings.Join(arr, ","))
}

func interpolateTemplate(tpl string, colCount, cursor int) (string, int) {
	limit := cursor + colCount
	arr := make([]any, colCount)
	i := 0

	for cursor < limit {
		cursor++
		arr[i] = cursor
		i++
	}

	return fmt.Sprintf(tpl, arr...), cursor
}

func createInterpolatedTemplate(cursor int, cols [][2]string) (int, string) {
	count := len(cols)
	arr := make([]string, count)
	for i := 0; i < count; i++ {
		arr[i] = fmt.Sprintf("$%d::%s", cursor+i, cols[i][0])
	}
	return cursor + count, fmt.Sprintf("(%s)", strings.Join(arr, ", "))
}

// checkRowShape reports ErrRowShape when row's columns differ from cols, or when its value count
// differs from its column count. i is the row's position, for the error message.
func checkRowShape(cols []string, row Bulkable, i int) error {
	if !slices.Equal(row.Cols(), cols) || len(row.Row()) != len(cols) {
		return fmt.Errorf("%w: row %d", ErrRowShape, i)
	}

	return nil
}
