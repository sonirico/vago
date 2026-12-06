package mysql

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/sonirico/vago/lol"
)

// PoolConfig sizes the connection pool Open sets up. A zero field leaves the database/sql
// default in place.
type PoolConfig struct {
	// MaxConns caps both the open and the idle connections.
	MaxConns int
	// ConnMaxLifetime closes a connection once it is this old.
	ConnMaxLifetime time.Duration
}

// Open opens a pool to the MySQL database dsn names, sized by pool, and pings it.
func Open(log lol.Logger, dsn string, pool PoolConfig) (*sql.DB, error) {
	conn, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	configurePool(conn, pool)

	if err = conn.Ping(); err != nil {
		return nil, errors.Join(fmt.Errorf("failed to ping database: %w", err), conn.Close())
	}
	log.Debug().Msg("mysql connected")

	return conn, nil
}

func configurePool(conn *sql.DB, pool PoolConfig) {
	if pool.MaxConns > 0 {
		conn.SetMaxOpenConns(pool.MaxConns)
		conn.SetMaxIdleConns(pool.MaxConns)
	}
	if pool.ConnMaxLifetime > 0 {
		conn.SetConnMaxLifetime(pool.ConnMaxLifetime)
	}
}

// DSNConfig holds the connection settings FormatDSN renders into a DSN.
type DSNConfig struct {
	Addr, User, Password, DBName string
	Params                       map[string]string
}

// FormatDSN renders c as a TCP DSN with client-side parameter interpolation disabled.
func FormatDSN(c DSNConfig) string {
	cfg := mysql.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = c.Addr
	cfg.User = c.User
	cfg.Passwd = c.Password
	cfg.DBName = c.DBName
	cfg.Params = c.Params
	cfg.InterpolateParams = false
	return cfg.FormatDSN()
}
