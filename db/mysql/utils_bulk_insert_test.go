package mysql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sonirico/vago/db"
)

type testRow struct {
	cols []string
	vals []any
}

func (r testRow) Cols() []string { return r.cols }
func (r testRow) Row() []any     { return r.vals }

func newTestRow(a, b any) testRow {
	return testRow{cols: []string{"a", "b"}, vals: []any{a, b}}
}

func newTestRows(rows ...testRow) db.BulkableRanger {
	return db.BulkRanger[testRow](rows)
}

func TestBulkInsertSQL(t *testing.T) {
	t.Parallel()

	t.Run("no rows returns ErrEmptyBulk", func(t *testing.T) {
		t.Parallel()

		_, err := BulkInsertSQL(newTestRows(), "t", OnConflictUpdate)

		require.ErrorIs(t, err, db.ErrEmptyBulk)
	})

	t.Run("OnConflictUnspecified returns ErrUnknownOnConflict", func(t *testing.T) {
		t.Parallel()

		_, err := BulkInsertSQL(newTestRows(newTestRow("a1", "b1")), "t", OnConflictUnspecified)

		require.ErrorIs(t, err, ErrUnknownOnConflict)
	})

	t.Run("an OnConflict past the last strategy returns ErrUnknownOnConflict", func(t *testing.T) {
		t.Parallel()

		_, err := BulkInsertSQL(newTestRows(newTestRow("a1", "b1")), "t", OnConflictReplace+1)

		require.ErrorIs(t, err, ErrUnknownOnConflict)
	})

	cases := []struct {
		name       string
		rows       db.BulkableRanger
		onConflict OnConflict
		wantQuery  string
		wantArgs   []any
	}{
		{
			name:       "one row yields one tuple",
			rows:       newTestRows(newTestRow("a1", "b1")),
			onConflict: OnConflictIgnore,
			wantQuery:  "INSERT IGNORE INTO t (a, b) VALUES (?,?)",
			wantArgs:   []any{"a1", "b1"},
		},
		{
			name:       "two rows yield two tuples with row-major args",
			rows:       newTestRows(newTestRow("a1", "b1"), newTestRow("a2", "b2")),
			onConflict: OnConflictIgnore,
			wantQuery:  "INSERT IGNORE INTO t (a, b) VALUES (?,?), (?,?)",
			wantArgs:   []any{"a1", "b1", "a2", "b2"},
		},
		{
			name:       "OnConflictUpdate sets every column from the new row",
			rows:       newTestRows(newTestRow("a1", "b1")),
			onConflict: OnConflictUpdate,
			wantQuery:  "INSERT INTO t (a, b) VALUES (?,?) AS new ON DUPLICATE KEY UPDATE a = new.a, b = new.b",
			wantArgs:   []any{"a1", "b1"},
		},
		{
			name:       "OnConflictReplace writes a REPLACE",
			rows:       newTestRows(newTestRow("a1", "b1")),
			onConflict: OnConflictReplace,
			wantQuery:  "REPLACE INTO t (a, b) VALUES (?,?)",
			wantArgs:   []any{"a1", "b1"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stmt, err := BulkInsertSQL(tc.rows, "t", tc.onConflict)

			require.NoError(t, err)
			assert.Equal(t, tc.wantQuery, stmt.Query)
			assert.Equal(t, tc.wantArgs, stmt.Args)
		})
	}

	shapeCases := []struct {
		name string
		rows db.BulkableRanger
	}{
		{
			name: "a row with fewer values than columns returns ErrRowShape",
			rows: newTestRows(testRow{cols: []string{"a", "b"}, vals: []any{"a1"}}),
		},
		{
			name: "a row whose columns differ from the first row's returns ErrRowShape",
			rows: newTestRows(newTestRow("a1", "b1"), testRow{cols: []string{"b", "a"}, vals: []any{"b2", "a2"}}),
		},
	}
	for _, tc := range shapeCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := BulkInsertSQL(tc.rows, "t", OnConflictUpdate)

			require.ErrorIs(t, err, db.ErrRowShape)
		})
	}
}
