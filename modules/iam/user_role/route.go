package userrole

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/iam/role"
	"github.com/ynvara/veltris-service/modules/iam/user"
)

// Module implements the user_role feature module.
type Module struct {
	controller *controller
	entityRepo *entity.Repository
}

// NewModule creates a new user_role Module.
func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	userRepo := user.NewRepository(db)
	roleRepo := role.NewRepository(db)
	svc := NewService(repo, userRepo, roleRepo)
	return &Module{
		controller: &controller{service: svc},
		entityRepo: entity.NewRepository(db),
	}
}

// RegisterRoutes registers user_role CRUD endpoints on the given Echo group.
// Every endpoint requires a valid X-Entity-Key header.
func (m *Module) RegisterRoutes(g *echo.Group) {
	userRoles := g.Group("/user-roles", middleware.RequireEntityKey(m.entityRepo))
	userRoles.POST("", m.controller.create)
	userRoles.GET("", m.controller.list)
	userRoles.GET("/:id", m.controller.getByID)
	userRoles.PATCH("/:id", m.controller.update)
	userRoles.DELETE("/:id", m.controller.delete)
}
