package migrations

import (
	"log/slog"

	"github.com/muety/wakapi/models"
	"gorm.io/gorm"
)

func hasRun(name string, db *gorm.DB) bool {
	lookupResult := db.Where(`"key" = ?`, name).First(&models.KeyStringValue{})
	if lookupResult.Error == nil && lookupResult.RowsAffected > 0 {
		slog.Info("no need to migrate", "name", name)
		return true
	}
	return false
}

func setHasRun(name string, db *gorm.DB) {
	if err := db.Create(&models.KeyStringValue{
		Key:   name,
		Value: "done",
	}).Error; err != nil {
		slog.Error("failed to mark migration as run", "name", name, "error", err)
	}
}
