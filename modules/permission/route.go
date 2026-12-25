package permission

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/modules/entity"
)

// Module implements the permission feature module.
type Module struct {
	controller *controller
	entityRepo *entity.Repository
}

// NewModule creates a new permission Module.
func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	svc := NewService(repo)
	return &Module{
		controller: &controller{service: svc},
		entityRepo: entity.NewRepository(db),
	}
}

// RegisterRoutes registers permission CRUD endpoints on the given Echo group.
// Every endpoint requires a valid X-Entity-Key header.
func (m *Module) RegisterRoutes(g *echo.Group) {
	permissions := g.Group("/permissions", middleware.RequireEntityKey(m.entityRepo))
	permissions.POST("", m.controller.create)
	permissions.GET("", m.controller.list)
	permissions.GET("/slug/:slug", m.controller.getBySlug)
	permissions.GET("/:id", m.controller.getByID)
	permissions.PATCH("/:id", m.controller.update)
	permissions.DELETE("/:id", m.controller.delete)
}
