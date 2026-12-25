package rolepermission

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/role"
)

// Module implements the role_permission feature module.
type Module struct {
	controller *controller
	entityRepo *entity.Repository
}

// NewModule creates a new role_permission Module.
func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	roleRepo := role.NewRepository(db)
	permRepo := permission.NewRepository(db)
	svc := NewService(repo, roleRepo, permRepo)
	return &Module{
		controller: &controller{service: svc},
		entityRepo: entity.NewRepository(db),
	}
}

// RegisterRoutes registers role_permission CRUD endpoints on the given Echo group.
// Every endpoint requires a valid X-Entity-Key header.
func (m *Module) RegisterRoutes(g *echo.Group) {
	rolePermissions := g.Group("/role-permissions", middleware.RequireEntityKey(m.entityRepo))
	rolePermissions.POST("", m.controller.create)
	rolePermissions.GET("", m.controller.list)
	rolePermissions.GET("/:id", m.controller.getByID)
	rolePermissions.PATCH("/:id", m.controller.update)
	rolePermissions.DELETE("/:id", m.controller.delete)
}
