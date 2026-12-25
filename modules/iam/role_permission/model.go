package rolepermission

import (
	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/database"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/role"
)

// RolePermission maps roles to permissions within an entity.
// The combination of (entity_id, role_id, permission_id) is unique.
type RolePermission struct {
	database.BaseModel
	EntityID     uuid.UUID             `gorm:"type:uuid;not null;uniqueIndex:idx_role_permissions_unique"`
	Entity       entity.Entity         `gorm:"foreignKey:EntityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	RoleID       uuid.UUID             `gorm:"type:uuid;not null;uniqueIndex:idx_role_permissions_unique"`
	Role         role.Role             `gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	PermissionID uuid.UUID             `gorm:"type:uuid;not null;uniqueIndex:idx_role_permissions_unique"`
	Permission   permission.Permission `gorm:"foreignKey:PermissionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Create       bool                  `gorm:"not null;default:false"`
	Read         bool                  `gorm:"not null;default:false"`
	Update       bool                  `gorm:"not null;default:false"`
	Delete       bool                  `gorm:"not null;default:false"`
}

// TableName overrides the default table name.
func (RolePermission) TableName() string {
	return "role_permissions"
}
