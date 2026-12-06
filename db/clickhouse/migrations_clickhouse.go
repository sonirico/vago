package clickhouse

import (
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	migrateclickhouse "github.com/golang-migrate/migrate/v4/database/clickhouse"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/sonirico/vago/lol"

	"github.com/sonirico/vago/db"
)

func LaunchClickhouse(cfg db.MigrationsConfig, action string, logger lol.Logger) error {
	if err := db.ValidateMigrationAction(action); err != nil {
		return err
	}

	log := logger.With(lol.Fields{"database": "clickhouse"})
	conn, err := OpenClickhouse(cfg.Url, log)

	if err != nil {
		return fmt.Errorf("cannot connect to clickhouse: %w", err)
	}

	driver, err := migrateclickhouse.WithInstance(conn, &migrateclickhouse.Config{})
	if err != nil {
		return fmt.Errorf("with instance: %w", err)
	}

	defer func() { _ = driver.Close() }()

	m, err := migrate.NewWithDatabaseInstance(cfg.MigrationsPath, "clickhouse", driver)
	if err != nil {
		return fmt.Errorf("new with database instance: %w", err)
	}

	switch action {
	case string(db.ActionUp):
		err = m.Up()
	case string(db.ActionDown):
		err = m.Steps(-1)
	default:
		return fmt.Errorf(
			"unknown migration action %q: expected %q or %q",
			action, db.ActionUp, db.ActionDown,
		)
	}

	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Warn().Msg("No changes to apply")
		} else {
			return fmt.Errorf("migrate action failed: %w", err)
		}
	}

	return nil
}
