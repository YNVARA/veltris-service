package userpermissionadditional

import (
	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/database"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/user"
)

// UserPermissionAdditional maps additional permissions directly to users within an entity.
// The combination of (entity_id, user_id, permission_id) is unique.
type UserPermissionAdditional struct {
	database.BaseModel
	EntityID     uuid.UUID             `gorm:"type:uuid;not null;uniqueIndex:idx_user_perm_add_unique"`
	Entity       entity.Entity         `gorm:"foreignKey:EntityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	UserID       uuid.UUID             `gorm:"type:uuid;not null;uniqueIndex:idx_user_perm_add_unique"`
	User         user.User             `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	PermissionID uuid.UUID             `gorm:"type:uuid;not null;uniqueIndex:idx_user_perm_add_unique"`
	Permission   permission.Permission `gorm:"foreignKey:PermissionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Create       bool                  `gorm:"not null;default:false"`
	Read         bool                  `gorm:"not null;default:false"`
	Update       bool                  `gorm:"not null;default:false"`
	Delete       bool                  `gorm:"not null;default:false"`
}

// TableName overrides the default table name.
func (UserPermissionAdditional) TableName() string {
	return "user_permission_additional"
}
