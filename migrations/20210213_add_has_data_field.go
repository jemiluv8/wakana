package migrations

import (
	"github.com/muety/wakapi/config"
	"gorm.io/gorm"
)

func init() {
	const name = "20210213-add_has_data_field"
	f := migrationFunc{
		name: name,
		f: func(db *gorm.DB, _ *config.Config) error {
			if hasRun(name, db) {
				return nil
			}

			// Fresh databases no longer have the inactive-account cleanup field.
			if db.Migrator().HasColumn("users", "has_data") {
				if err := db.Exec("UPDATE users SET has_data = TRUE").Error; err != nil {
					return err
				}
			}

			setHasRun(name, db)
			return nil
		},
	}

	registerPostMigration(f)
}
