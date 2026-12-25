package entity

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Entity represents an entity record in the entities table.
type Entity struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey"`
	Name      string         `gorm:"type:varchar(255);not null"`
	Cors      string         `gorm:"type:text;not null"`
	Key       string         `gorm:"type:varchar(255);uniqueIndex;not null"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// TableName overrides the default table name.
func (Entity) TableName() string {
	return "entities"
}

// BeforeCreate ensures a UUID is assigned before inserting a new entity.
func (e *Entity) BeforeCreate(_ *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}
