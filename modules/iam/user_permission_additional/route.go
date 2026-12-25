package userpermissionadditional

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/modules/entity"
	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/user"
)

// Module implements the user_permission_additional feature module.
type Module struct {
	controller *controller
	entityRepo *entity.Repository
}

// NewModule creates a new user_permission_additional Module.
func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	userRepo := user.NewRepository(db)
	permRepo := permission.NewRepository(db)
	svc := NewService(repo, userRepo, permRepo)
	return &Module{
		controller: &controller{service: svc},
		entityRepo: entity.NewRepository(db),
	}
}

// RegisterRoutes registers user_permission_additional CRUD endpoints on the given Echo group.
// Every endpoint requires a valid X-Entity-Key header.
func (m *Module) RegisterRoutes(g *echo.Group) {
	group := g.Group("/user-permission-additional", middleware.RequireEntityKey(m.entityRepo))
	group.POST("", m.controller.create)
	group.GET("", m.controller.list)
	group.GET("/:id", m.controller.getByID)
	group.PATCH("/:id", m.controller.update)
	group.DELETE("/:id", m.controller.delete)
}
