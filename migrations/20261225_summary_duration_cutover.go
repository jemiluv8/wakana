package migrations

import (
	"errors"
	"strconv"

	"github.com/muety/wakapi/config"
	"github.com/muety/wakapi/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func init() {
	registerPostMigration(migrationFunc{
		name: "20261225-summary-duration-cutover",
		f: func(db *gorm.DB, _ *config.Config) error {
			var cutoff models.KeyStringValue
			err := db.Where(&models.KeyStringValue{Key: models.SummaryCutoverKey}).Take(&cutoff).Error
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}

			var lastID uint64
			if err := db.Model(&models.Summary{}).Select("COALESCE(MAX(id), 0)").Scan(&lastID).Error; err != nil {
				return err
			}
			cutoff = models.KeyStringValue{Key: models.SummaryCutoverKey, Value: strconv.FormatUint(lastID, 10)}
			return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&cutoff).Error
		},
	})
}
