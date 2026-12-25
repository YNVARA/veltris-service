package permission

import (
	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/database"
	"github.com/ynvara/veltris-service/modules/entity"
)

// Permission represents a permission record in the permissions table.
// The combination of (entity_id, permission) is unique, allowing the same permission across different entities.
type Permission struct {
	database.BaseModel
	EntityID   uuid.UUID     `gorm:"type:uuid;not null;uniqueIndex:idx_permissions_entity_permission;uniqueIndex:idx_permissions_entity_slug"`
	Entity     entity.Entity `gorm:"foreignKey:EntityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Permission string        `gorm:"type:varchar(255);not null;uniqueIndex:idx_permissions_entity_permission"`
	Slug       string        `gorm:"type:varchar(255);not null;uniqueIndex:idx_permissions_entity_slug"`
	ParentID   *uuid.UUID    `gorm:"type:uuid;index"`
	Parent     *Permission   `gorm:"foreignKey:ParentID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

// TableName overrides the default table name.
func (Permission) TableName() string {
	return "permissions"
}
