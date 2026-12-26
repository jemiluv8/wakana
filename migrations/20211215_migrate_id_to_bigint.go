package migrations

import (
	"github.com/muety/wakapi/config"
	"gorm.io/gorm"
	"log/slog"
)

func init() {
	// Keep the historical name used in the migration table.
	const name = "20211215-migrate_id_to_bigint-add_has_data_field"
	f := migrationFunc{
		name: name,
		f: func(db *gorm.DB, _ *config.Config) error {
			if hasRun(name, db) {
				return nil
			}

			slog.Info("this may take a while!")

			if err := db.Transaction(func(tx *gorm.DB) error {
				if err := tx.Exec("ALTER TABLE heartbeats ALTER COLUMN id TYPE BIGINT").Error; err != nil {
					return err
				}
				return tx.Exec("ALTER TABLE summary_items ALTER COLUMN id TYPE BIGINT").Error
			}); err != nil {
				return err
			}

			setHasRun(name, db)
			return nil
		},
	}

	registerPostMigration(f)
}
