package userrole

import (
	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/database"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/iam/role"
	"github.com/ynvara/veltris-service/modules/iam/user"
)

// UserRole maps users to roles within an entity.
// The combination of (entity_id, user_id, role_id) is unique.
type UserRole struct {
	database.BaseModel
	EntityID uuid.UUID     `gorm:"type:uuid;not null;uniqueIndex:idx_user_roles_unique"`
	Entity   entity.Entity `gorm:"foreignKey:EntityID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	UserID   uuid.UUID     `gorm:"type:uuid;not null;uniqueIndex:idx_user_roles_unique"`
	User     user.User     `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	RoleID   uuid.UUID     `gorm:"type:uuid;not null;uniqueIndex:idx_user_roles_unique"`
	Role     role.Role     `gorm:"foreignKey:RoleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

// TableName overrides the default table name.
func (UserRole) TableName() string {
	return "user_roles"
}
