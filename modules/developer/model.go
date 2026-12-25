package developer

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Developer represents a developer record in the developers table.
type Developer struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Name         string         `gorm:"type:varchar(255);not null"`
	Email        string         `gorm:"type:varchar(255);uniqueIndex;not null"`
	PasswordHash string         `gorm:"type:text;not null"`
	CreatedAt    time.Time      `gorm:"autoCreateTime"`
	UpdatedAt    time.Time      `gorm:"autoUpdateTime"`
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

// TableName overrides the default table name.
func (Developer) TableName() string {
	return "developers"
}

// BeforeCreate ensures a UUID is assigned before inserting a new developer.
func (d *Developer) BeforeCreate(_ *gorm.DB) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	return nil
}
