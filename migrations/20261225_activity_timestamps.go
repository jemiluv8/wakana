package migrations

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// Convert legacy UTC wall-clock values before AutoMigrate can cast them using
// the connection's timezone. Fresh installs get the types from the models.
func migrateActivityTimestamps(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		for _, table := range []struct {
			name    string
			columns []string
			newType string
		}{
			{"heartbeats", []string{"time", "created_at"}, "timestamptz(3)"},
			{"summaries", []string{"from_time", "to_time"}, "timestamptz"},
		} {
			var legacy []string
			err := tx.Raw(`
				SELECT attname FROM pg_attribute
				WHERE attrelid = to_regclass(?) AND attname IN (?)
				  AND atttypid = 'timestamp without time zone'::regtype
				  AND NOT attisdropped ORDER BY attnum`, table.name, table.columns).Scan(&legacy).Error
			if err != nil {
				return err
			}
			if len(legacy) == 0 {
				continue
			}

			// A UTC session also makes a repeat cast safe if another migration
			// finishes between the catalog lookup and the ALTER TABLE lock.
			if err := tx.Exec("SET LOCAL TIME ZONE 'UTC'").Error; err != nil {
				return err
			}
			var changes []string
			for _, column := range legacy {
				changes = append(changes, fmt.Sprintf("ALTER COLUMN %q TYPE %s USING %q AT TIME ZONE 'UTC'", column, table.newType, column))
			}
			if err := tx.Exec("ALTER TABLE " + table.name + " " + strings.Join(changes, ", ")).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
