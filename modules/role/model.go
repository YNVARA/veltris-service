package role

import (
	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/database"
	"github.com/ynvara/veltris-service/modules/entity"
)

// Role represents a role record in the roles table.
// The combination of (entity_id, role) is unique, allowing the same role across different entities.
type Role struct {
	database.BaseModel
	EntityID uuid.UUID     `gorm:"type:uuid;not null;uniqueIndex:idx_roles_entity_role;uniqueIndex:idx_roles_entity_slug"`
	Entity   entity.Entity `gorm:"foreignKey:EntityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Role     string        `gorm:"type:varchar(255);not null;uniqueIndex:idx_roles_entity_role"`
	Slug     string        `gorm:"type:varchar(255);not null;uniqueIndex:idx_roles_entity_slug"`
}

// TableName overrides the default table name.
func (Role) TableName() string {
	return "roles"
}
