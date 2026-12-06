package mysql

import (
	"database/sql"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/sonirico/vago/lol"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpen(t *testing.T) {
	t.Parallel()

	t.Run("a DSN the driver cannot parse is an error", func(t *testing.T) {
		t.Parallel()

		// Act
		conn, err := Open(lol.NewNoopLogger(), "not a dsn", PoolConfig{MaxConns: 1})

		// Assert
		require.ErrorContains(t, err, "open mysql")
		assert.Nil(t, conn)
	})

	t.Run("an unreachable server fails the ping with a connection error", func(t *testing.T) {
		t.Parallel()

		// Arrange
		dsn := FormatDSN(DSNConfig{Addr: "127.0.0.1:1"})

		// Act
		conn, err := Open(lol.NewNoopLogger(), dsn, PoolConfig{MaxConns: 1})

		// Assert
		require.ErrorContains(t, err, "failed to ping database")
		assert.True(t, IsConnectionError(err))
		assert.Nil(t, conn)
	})
}

func TestConfigurePool(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name         string
		pool         PoolConfig
		wantMaxConns int
	}

	tests := []testCase{
		{name: "caps the pool at MaxConns", pool: PoolConfig{MaxConns: 3}, wantMaxConns: 3},
		{name: "a zero MaxConns keeps the database/sql default", pool: PoolConfig{}, wantMaxConns: 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// Arrange
			conn, err := sql.Open("mysql", FormatDSN(DSNConfig{Addr: "db.local:3306"}))
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, conn.Close()) })

			// Act
			configurePool(conn, tc.pool)

			// Assert
			assert.Equal(t, tc.wantMaxConns, conn.Stats().MaxOpenConnections)
		})
	}

	t.Run("a ConnMaxLifetime is applied without error", func(t *testing.T) {
		t.Parallel()

		conn, err := sql.Open("mysql", FormatDSN(DSNConfig{Addr: "db.local:3306"}))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, conn.Close()) })

		assert.NotPanics(t, func() {
			configurePool(conn, PoolConfig{ConnMaxLifetime: time.Minute})
		})
	})
}

func TestFormatDSN(t *testing.T) {
	t.Parallel()

	t.Run("round-trips through the driver parser", func(t *testing.T) {
		t.Parallel()

		// Arrange
		c := DSNConfig{
			Addr:     "db.local:3306",
			User:     "user",
			Password: "p@ss/word",
			DBName:   "app",
			Params:   map[string]string{"unique_checks": "0"},
		}

		// Act
		parsed, err := mysql.ParseDSN(FormatDSN(c))

		// Assert
		require.NoError(t, err)
		assert.Equal(t, c.Addr, parsed.Addr)
		assert.Equal(t, c.User, parsed.User)
		assert.Equal(t, c.Password, parsed.Passwd)
		assert.Equal(t, c.DBName, parsed.DBName)
		assert.Equal(t, "tcp", parsed.Net)
		assert.False(t, parsed.InterpolateParams)
		assert.Equal(t, "0", parsed.Params["unique_checks"])
	})
}
