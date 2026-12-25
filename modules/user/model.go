package user

import (
	"time"

	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/database"
	"github.com/ynvara/veltris-service/modules/entity"
)

// User represents a user record in the users table.
// The combination of (entity_id, value) is unique, allowing the same value across different entities.
type User struct {
	database.BaseModel
	EntityID     uuid.UUID     `gorm:"type:uuid;not null;uniqueIndex:idx_users_entity_value;uniqueIndex:idx_users_entity_slug"`
	Entity       entity.Entity `gorm:"foreignKey:EntityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Name         string        `gorm:"type:varchar(255);not null"`
	Slug         string        `gorm:"type:varchar(255);not null;uniqueIndex:idx_users_entity_slug"`
	Value        string        `gorm:"type:varchar(255);not null;uniqueIndex:idx_users_entity_value"`
	PasswordHash string        `gorm:"type:text;not null"`
	VerifiedAt   *time.Time    `gorm:"type:timestamptz"`
}

// TableName overrides the default table name.
func (User) TableName() string {
	return "users"
}
