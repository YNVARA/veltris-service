package database

import (
	"fmt"
	"log/slog"

	"gorm.io/gorm"
)

// Migrate runs GORM AutoMigrate for the given models.
func Migrate(db *gorm.DB, log *slog.Logger, models ...any) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}
	log.Info("Database migration completed", "models", len(models))
	return nil
}
