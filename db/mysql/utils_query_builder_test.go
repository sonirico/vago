package mysql

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sonirico/vago/db"
)

// newTestSelectFromT returns Select([]string{"id"}).From("t"), the most common base query used
// throughout these tests.
func newTestSelectFromT() *QueryBuilder {
	return Select([]string{"id"}).From("t")
}

func TestSelect(t *testing.T) {
	t.Parallel()

	t.Run("no columns is returned by Build as ErrNoColumns", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			columns []string
		}{
			{"nil slice", nil},
			{"empty slice", []string{}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				// Act
				stmt, err := Select(tc.columns).From("t").Build()

				// Assert
				require.ErrorIs(t, err, ErrNoColumns)
				assert.Equal(t, db.Statement{}, stmt)
			})
		}
	})

	t.Run("Build", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			columns   []string
			wantQuery string
		}{
			{"single column", []string{"id"}, "SELECT id"},
			{"multiple columns joined with comma", []string{"id", "name"}, "SELECT id, name"},
			{"duplicate columns not deduped", []string{"id", "id"}, "SELECT id, id"},
			{
				"column names embedded verbatim without quoting",
				[]string{"my col", "schema.field"},
				"SELECT my col, schema.field",
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				// Act
				stmt, err := Select(tc.columns).Build()

				// Assert
				require.NoError(t, err)
				assert.Equal(t, tc.wantQuery, stmt.Query)
				assert.Nil(t, stmt.Args)
			})
		}
	})
}

func TestQueryBuilderFrom(t *testing.T) {
	t.Parallel()

	t.Run("an empty table is returned by Build as ErrNoTable", func(t *testing.T) {
		t.Parallel()

		// Act
		stmt, err := Select([]string{"id"}).From("").Build()

		// Assert
		require.ErrorIs(t, err, ErrNoTable)
		assert.Equal(t, db.Statement{}, stmt)
	})

	t.Run("appends the FROM clause", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			columns   []string
			table     string
			wantQuery string
		}{
			{"simple table name", []string{"id"}, "my_table", "SELECT id FROM my_table"},
			{"schema-qualified table name", []string{"data"}, "schema.table", "SELECT data FROM schema.table"},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				stmt, err := Select(tc.columns).From(tc.table).Build()

				require.NoError(t, err)
				assert.Equal(t, tc.wantQuery, stmt.Query)
			})
		}
	})

	t.Run("called twice appends both clauses", func(t *testing.T) {
		t.Parallel()

		stmt, err := Select([]string{"id"}).From("t1").From("t2").Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t1 FROM t2", stmt.Query)
	})
}

func TestQueryBuilderWhere(t *testing.T) {
	t.Parallel()

	t.Run("an empty clause is a no-op", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().Where("").Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t", stmt.Query)
		assert.Nil(t, stmt.Args)
	})

	t.Run("the first call appends WHERE", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().Where("id = ?", 1).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t WHERE id = ?", stmt.Query)
		assert.Equal(t, []any{1}, stmt.Args)
	})

	t.Run("the second call appends AND", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().Where("a = ?", 1).Where("b = ?", 2).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t WHERE a = ? AND b = ?", stmt.Query)
		assert.Equal(t, []any{1, 2}, stmt.Args)
	})

	t.Run("args are accumulated in order", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().Where("a = ? AND b = ?", 10, 20).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t WHERE a = ? AND b = ?", stmt.Query)
		assert.Equal(t, []any{10, 20}, stmt.Args)
	})

	t.Run("a WHERE inside the table does not turn the first call into AND", func(t *testing.T) {
		t.Parallel()

		// Arrange
		q := Select([]string{"id"}).From("(SELECT 1 WHERE 1=1) AS sub")

		// Act
		stmt, err := q.Where("a = ?", 1).Where("b = ?", 2).Build()

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM (SELECT 1 WHERE 1=1) AS sub WHERE a = ? AND b = ?", stmt.Query)
	})

	t.Run("args without placeholders are still accumulated", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().Where("1=1", "extra1", "extra2").Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t WHERE 1=1", stmt.Query)
		assert.Equal(t, []any{"extra1", "extra2"}, stmt.Args)
	})
}

func TestQueryBuilderWhereIn(t *testing.T) {
	t.Parallel()

	t.Run("no values is returned by Build as ErrNoValues", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			ids  []any
		}{
			{"nil slice", nil},
			{"empty slice", []any{}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				// Act
				stmt, err := newTestSelectFromT().WhereIn("id", tc.ids).Build()

				// Assert
				require.ErrorIs(t, err, ErrNoValues)
				assert.Equal(t, db.Statement{}, stmt)
			})
		}
	})

	t.Run("an error survives the rest of the chain", func(t *testing.T) {
		t.Parallel()

		// Act
		_, err := newTestSelectFromT().WhereIn("id", nil).Where("a = ?", 1).Limit(1).Build()

		// Assert
		require.ErrorIs(t, err, ErrNoValues)
	})

	t.Run("appends the IN clause", func(t *testing.T) {
		t.Parallel()

		a, b := []byte{1}, []byte{2}
		tests := []struct {
			name      string
			ids       []any
			wantQuery string
			wantArgs  []any
		}{
			{"single id", []any{a}, "SELECT id FROM t WHERE id IN (?)", []any{a}},
			{"multiple ids", []any{a, b}, "SELECT id FROM t WHERE id IN (?,?)", []any{a, b}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				stmt, err := newTestSelectFromT().WhereIn("id", tc.ids).Build()

				require.NoError(t, err)
				assert.Equal(t, tc.wantQuery, stmt.Query)
				assert.Equal(t, tc.wantArgs, stmt.Args)
			})
		}
	})

	t.Run("is AND-ed with an existing WHERE", func(t *testing.T) {
		t.Parallel()

		a := []byte{1}

		stmt, err := newTestSelectFromT().Where("score > ?", 80).WhereIn("id", []any{a}).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t WHERE score > ? AND id IN (?)", stmt.Query)
		assert.Equal(t, []any{80, a}, stmt.Args)
	})
}

func TestQueryBuilderOrderBy(t *testing.T) {
	t.Parallel()

	t.Run("empty columns is a no-op", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().OrderBy([]string{}, true).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t", stmt.Query)
	})

	t.Run("direction", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			asc     bool
			wantSQL string
		}{
			{"asc=true appends ASC", true, "SELECT id FROM t ORDER BY score ASC"},
			{"asc=false appends DESC", false, "SELECT id FROM t ORDER BY score DESC"},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				stmt, err := newTestSelectFromT().OrderBy([]string{"score"}, tc.asc).Build()

				require.NoError(t, err)
				assert.Equal(t, tc.wantSQL, stmt.Query)
			})
		}
	})

	t.Run("multiple columns are joined with comma", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().OrderBy([]string{"a", "b"}, true).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t ORDER BY a, b ASC", stmt.Query)
	})

	t.Run("a second call is ignored", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().
			OrderBy([]string{"a"}, true).
			OrderBy([]string{"b"}, false).
			Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t ORDER BY a ASC", stmt.Query)
	})

	t.Run("column names are embedded verbatim", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().OrderBy([]string{"my col", "schema.field"}, true).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t ORDER BY my col, schema.field ASC", stmt.Query)
	})

	t.Run("an ORDER BY inside the table does not hide the first call", func(t *testing.T) {
		t.Parallel()

		// Arrange
		q := Select([]string{"id"}).From("(SELECT 1 ORDER BY 1 LIMIT 1) AS sub")

		// Act
		stmt, err := q.OrderBy([]string{"id"}, true).Build()

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM (SELECT 1 ORDER BY 1 LIMIT 1) AS sub ORDER BY id ASC", stmt.Query)
	})
}

func TestQueryBuilderLimit(t *testing.T) {
	t.Parallel()

	t.Run("a value that is not positive is a no-op", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name  string
			limit int
		}{
			{"zero", 0},
			{"negative", -5},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				stmt, err := newTestSelectFromT().Limit(tc.limit).Build()

				require.NoError(t, err)
				assert.Equal(t, "SELECT id FROM t", stmt.Query)
				assert.Nil(t, stmt.Args)
			})
		}
	})

	t.Run("a positive value appends LIMIT and binds it as an int", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().Limit(10).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t LIMIT ?", stmt.Query)
		assert.Equal(t, []any{10}, stmt.Args)
	})

	t.Run("called twice appends both clauses", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().Limit(5).Limit(10).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id FROM t LIMIT ? LIMIT ?", stmt.Query)
		assert.Equal(t, []any{5, 10}, stmt.Args)
	})
}

func TestQueryBuilderBuild(t *testing.T) {
	t.Parallel()

	t.Run("a full chain returns the assembled statement", func(t *testing.T) {
		t.Parallel()

		stmt, err := Select([]string{"data"}).
			From("my_schema.my_table").
			Where("score > ?", 80).
			OrderBy([]string{"score"}, false).
			Limit(5).
			Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT data FROM my_schema.my_table WHERE score > ? ORDER BY score DESC LIMIT ?", stmt.Query)
		assert.Equal(t, []any{80, 5}, stmt.Args)
	})

	t.Run("no WHERE or LIMIT leaves args nil", func(t *testing.T) {
		t.Parallel()

		stmt, err := newTestSelectFromT().Build()

		require.NoError(t, err)
		assert.Nil(t, stmt.Args)
	})

	t.Run("called twice returns the same statement", func(t *testing.T) {
		t.Parallel()

		q := newTestSelectFromT().Where("x = ?", 1)

		stmt1, err1 := q.Build()
		stmt2, err2 := q.Build()

		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.Equal(t, stmt1, stmt2)
	})

	t.Run("without From returns the partial SQL without error", func(t *testing.T) {
		t.Parallel()

		stmt, err := Select([]string{"id"}).Build()

		require.NoError(t, err)
		assert.Equal(t, "SELECT id", stmt.Query)
		assert.Nil(t, stmt.Args)
	})

	t.Run("joins every recorded error", func(t *testing.T) {
		t.Parallel()

		_, err := Select(nil).From("").WhereIn("id", nil).Build()

		require.ErrorIs(t, err, ErrNoColumns)
		require.ErrorIs(t, err, ErrNoTable)
		require.ErrorIs(t, err, ErrNoValues)
	})
}

func TestDeleteBuilder(t *testing.T) {
	t.Parallel()

	t.Run("WhereIn with no values is returned by Build as ErrNoValues", func(t *testing.T) {
		t.Parallel()

		stmt, err := Delete("t").WhereIn("id", nil).Build()

		require.ErrorIs(t, err, ErrNoValues)
		assert.Equal(t, db.Statement{}, stmt)
	})

	cases := []struct {
		name      string
		build     func() *DeleteBuilder
		wantQuery string
		wantArgs  []any
	}{
		{
			name:      "no condition deletes the whole table",
			build:     func() *DeleteBuilder { return Delete("t") },
			wantQuery: "DELETE FROM t",
		},
		{
			name:      "WhereIn binds one placeholder per value",
			build:     func() *DeleteBuilder { return Delete("t").WhereIn("id", []any{1, 2}) },
			wantQuery: "DELETE FROM t WHERE id IN (?,?)",
			wantArgs:  []any{1, 2},
		},
		{
			name: "a second WhereIn is AND-ed instead of repeating WHERE",
			build: func() *DeleteBuilder {
				return Delete("t").WhereIn("id", []any{1}).WhereIn("kind", []any{"a", "b"})
			},
			wantQuery: "DELETE FROM t WHERE id IN (?) AND kind IN (?,?)",
			wantArgs:  []any{1, "a", "b"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stmt, err := tc.build().Build()

			require.NoError(t, err)
			assert.Equal(t, tc.wantQuery, stmt.Query)
			assert.Equal(t, tc.wantArgs, stmt.Args)
		})
	}
}

func TestJSONArrayFilterClause(t *testing.T) {
	t.Parallel()

	t.Run("returns empty when the input is invalid", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			column  string
			include []string
			exclude []string
		}{
			{"empty column", "", []string{"a"}, []string{"b"}},
			{"both lists nil", "tags", nil, nil},
			{"both lists empty", "tags", []string{}, []string{}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				clause, args := JSONArrayFilterClause(tc.column, tc.include, tc.exclude)

				assert.Equal(t, "", clause)
				assert.Nil(t, args)
			})
		}
	})

	t.Run("include only", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name       string
			include    []string
			wantClause string
			wantArgs   []any
		}{
			{
				name:       "single value",
				include:    []string{"alpha"},
				wantClause: "(JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$'))",
				wantArgs:   []any{"alpha"},
			},
			{
				name:       "multiple values OR-ed together",
				include:    []string{"alpha", "beta"},
				wantClause: "(JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$') OR JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$'))",
				wantArgs:   []any{"alpha", "beta"},
			},
			{
				name:       "duplicate values produce duplicate expressions",
				include:    []string{"a", "a"},
				wantClause: "(JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$') OR JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$'))",
				wantArgs:   []any{"a", "a"},
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				clause, args := JSONArrayFilterClause("tags", tc.include, nil)

				assert.Equal(t, tc.wantClause, clause)
				assert.Equal(t, tc.wantArgs, args)
			})
		}
	})

	t.Run("exclude only", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name       string
			exclude    []string
			wantClause string
			wantArgs   []any
		}{
			{
				name:       "single value",
				exclude:    []string{"gamma"},
				wantClause: "(NOT JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$'))",
				wantArgs:   []any{"gamma"},
			},
			{
				name:       "multiple values AND-ed together",
				exclude:    []string{"gamma", "delta"},
				wantClause: "(NOT JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$') AND NOT JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$'))",
				wantArgs:   []any{"gamma", "delta"},
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				clause, args := JSONArrayFilterClause("tags", nil, tc.exclude)

				assert.Equal(t, tc.wantClause, clause)
				assert.Equal(t, tc.wantArgs, args)
			})
		}
	})

	t.Run("both lists are combined with AND", func(t *testing.T) {
		t.Parallel()

		clause, args := JSONArrayFilterClause("tags", []string{"alpha"}, []string{"gamma"})

		assert.Equal(t,
			"(JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$')) AND (NOT JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$'))",
			clause,
		)
		assert.Equal(t, []any{"alpha", "gamma"}, args)
	})

	t.Run("the column is backtick quoted", func(t *testing.T) {
		t.Parallel()

		clause, _ := JSONArrayFilterClause("my_col", []string{"v"}, nil)

		assert.Contains(t, clause, "`my_col`")
	})

	t.Run("a value in both lists produces a contradiction without validation", func(t *testing.T) {
		t.Parallel()

		clause, args := JSONArrayFilterClause("tags", []string{"alpha"}, []string{"alpha"})

		assert.Contains(t, clause, "JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$')")
		assert.Contains(t, clause, "NOT JSON_CONTAINS(`tags`, JSON_QUOTE(?), '$')")
		assert.Equal(t, []any{"alpha", "alpha"}, args)
	})
}

func TestInsertBuilder(t *testing.T) {
	t.Parallel()

	t.Run("Build errors", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name    string
			build   func() (db.Statement, error)
			wantErr error
		}{
			{
				name:    "an empty table is ErrNoTable",
				build:   func() (db.Statement, error) { return Insert("").Columns("id").Values(1).Build() },
				wantErr: ErrNoTable,
			},
			{
				name:    "no columns is ErrNoColumns",
				build:   func() (db.Statement, error) { return Insert("t").Columns().Values(1).Build() },
				wantErr: ErrNoColumns,
			},
			{
				name:    "no rows is ErrEmptyBulk",
				build:   func() (db.Statement, error) { return Insert("t").Columns("a").Build() },
				wantErr: db.ErrEmptyBulk,
			},
			{
				name:    "too few values is ErrRowShape",
				build:   func() (db.Statement, error) { return Insert("t").Columns("a", "b").Values(1).Build() },
				wantErr: db.ErrRowShape,
			},
			{
				name:    "zero values for one column is ErrRowShape",
				build:   func() (db.Statement, error) { return Insert("t").Columns("a").Values().Build() },
				wantErr: db.ErrRowShape,
			},
			{
				name:    "too many values is ErrRowShape",
				build:   func() (db.Statement, error) { return Insert("t").Columns("a").Values(1, 2).Build() },
				wantErr: db.ErrRowShape,
			},
			{
				name: "a bad row after a good one is ErrRowShape",
				build: func() (db.Statement, error) {
					return Insert("t").Columns("a").Values(1).Values(2, 3).Build()
				},
				wantErr: db.ErrRowShape,
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				stmt, err := tc.build()

				require.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, db.Statement{}, stmt)
			})
		}
	})

	t.Run("Values does not panic on a count mismatch", func(t *testing.T) {
		t.Parallel()

		assert.NotPanics(t, func() {
			Insert("t").Columns("a", "b").Values(1)
		})
	})

	t.Run("Columns called twice overwrites the previous list", func(t *testing.T) {
		t.Parallel()

		stmt, err := Insert("t").Columns("a", "b").Columns("x").Values("v").Build()

		require.NoError(t, err)
		assert.Equal(t, "INSERT INTO t (x) VALUES (?)", stmt.Query)
		assert.Equal(t, []any{"v"}, stmt.Args)
	})

	t.Run("column names are embedded verbatim", func(t *testing.T) {
		t.Parallel()

		stmt, err := Insert("t").Columns("my col", "schema.field").Values("a", "b").Build()

		require.NoError(t, err)
		assert.Equal(t, "INSERT INTO t (my col, schema.field) VALUES (?,?)", stmt.Query)
	})

	t.Run("Values before Columns is validated against the final columns", func(t *testing.T) {
		t.Parallel()

		// Arrange
		b := Insert("t")
		b.Values(1, 2, 3)
		b.Columns("a")

		// Act
		_, err := b.Values(99).Build()

		// Assert
		require.ErrorIs(t, err, db.ErrRowShape)
	})

	t.Run("Values before Columns builds when the counts match", func(t *testing.T) {
		t.Parallel()

		// Arrange
		b := Insert("t")
		b.Values(1)
		b.Columns("a")

		// Act
		stmt, err := b.Build()

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "INSERT INTO t (a) VALUES (?)", stmt.Query)
	})

	t.Run("single row", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name      string
			table     string
			columns   []string
			values    []any
			wantQuery string
		}{
			{"single column", "t", []string{"a"}, []any{42}, "INSERT INTO t (a) VALUES (?)"},
			{
				"multiple columns",
				"schema.tbl",
				[]string{"c1", "c2", "c3"},
				[]any{1, 2, 3},
				"INSERT INTO schema.tbl (c1, c2, c3) VALUES (?,?,?)",
			},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				stmt, err := Insert(tc.table).Columns(tc.columns...).Values(tc.values...).Build()

				require.NoError(t, err)
				assert.Equal(t, tc.wantQuery, stmt.Query)
				assert.Equal(t, tc.values, stmt.Args)
			})
		}
	})

	t.Run("multiple rows build a multi-row insert with args in row-major order", func(t *testing.T) {
		t.Parallel()

		stmt, err := Insert("t").
			Columns("x", "y").
			Values(10, 20).
			Values(30, 40).
			Build()

		require.NoError(t, err)
		assert.Equal(t, "INSERT INTO t (x, y) VALUES (?,?), (?,?)", stmt.Query)
		assert.Equal(t, []any{10, 20, 30, 40}, stmt.Args)
	})

	t.Run("OnConflict sets the verb and suffix", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name       string
			onConflict OnConflict
			wantQuery  string
		}{
			{"unspecified", OnConflictUnspecified, "INSERT INTO t (a) VALUES (?)"},
			{"update", OnConflictUpdate, "INSERT INTO t (a) VALUES (?) AS new ON DUPLICATE KEY UPDATE a = new.a"},
			{"ignore", OnConflictIgnore, "INSERT IGNORE INTO t (a) VALUES (?)"},
			{"replace", OnConflictReplace, "REPLACE INTO t (a) VALUES (?)"},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				stmt, err := Insert("t").Columns("a").Values(1).OnConflict(tc.onConflict).Build()

				require.NoError(t, err)
				assert.Equal(t, tc.wantQuery, stmt.Query)
			})
		}
	})

	t.Run("Build called twice returns the same statement", func(t *testing.T) {
		t.Parallel()

		b := Insert("t").Columns("a").Values(1)

		stmt1, err1 := b.Build()
		stmt2, err2 := b.Build()

		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.Equal(t, stmt1, stmt2)
	})
}
