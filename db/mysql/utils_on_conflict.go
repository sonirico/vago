package mysql

import (
	"errors"
	"fmt"
	"strings"
)

// ErrUnknownOnConflict is returned for an OnConflict that names no strategy.
var ErrUnknownOnConflict = errors.New("mysql: unknown on-conflict strategy")

// OnConflict is what an INSERT does with a row whose key already exists. Its text form, read by
// UnmarshalText, is odku, ignore or replace.
type OnConflict int

const (
	// OnConflictUnspecified names no strategy: InsertBuilder writes a plain INSERT, which fails on
	// a repeated key, and BulkInsertSQL rejects it.
	OnConflictUnspecified OnConflict = iota
	// OnConflictUpdate overwrites every column of the existing row: INSERT ... ON DUPLICATE KEY
	// UPDATE. The last write wins. The statement reads the new row through the "AS new" alias,
	// which needs MySQL 8.0.19 or later; MariaDB does not support it.
	OnConflictUpdate
	// OnConflictIgnore keeps the existing row: INSERT IGNORE. The first write wins. IGNORE also turns
	// other row errors, such as a truncated value, into warnings.
	OnConflictIgnore
	// OnConflictReplace deletes the existing row and inserts the new one: REPLACE. The last write wins.
	OnConflictReplace
)

var onConflictNames = map[string]OnConflict{
	"odku":    OnConflictUpdate,
	"ignore":  OnConflictIgnore,
	"replace": OnConflictReplace,
}

func (c *OnConflict) UnmarshalText(text []byte) error {
	parsed, ok := onConflictNames[string(text)]
	if !ok {
		return fmt.Errorf("%w: %q, want odku, ignore or replace", ErrUnknownOnConflict, text)
	}
	*c = parsed
	return nil
}

func (c OnConflict) valid() bool {
	return c >= OnConflictUpdate && c <= OnConflictReplace
}

func (c OnConflict) verb() string {
	switch c {
	case OnConflictIgnore:
		return "INSERT IGNORE INTO "
	case OnConflictReplace:
		return "REPLACE INTO "
	default:
		return "INSERT INTO "
	}
}

func (c OnConflict) suffix(columns []string) string {
	if c != OnConflictUpdate {
		return ""
	}
	sets := make([]string, len(columns))
	for i, col := range columns {
		sets[i] = col + " = new." + col
	}
	return " AS new ON DUPLICATE KEY UPDATE " + strings.Join(sets, ", ")
}
