package role

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/modules/entity"
)

// Module implements the role feature module.
type Module struct {
	controller *controller
	entityRepo *entity.Repository
}

// NewModule creates a new role Module.
func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	svc := NewService(repo)
	return &Module{
		controller: &controller{service: svc},
		entityRepo: entity.NewRepository(db),
	}
}

// RegisterRoutes registers role CRUD endpoints on the given Echo group.
// Every endpoint requires a valid X-Entity-Key header.
func (m *Module) RegisterRoutes(g *echo.Group) {
	roles := g.Group("/roles", middleware.RequireEntityKey(m.entityRepo))
	roles.POST("", m.controller.create)
	roles.GET("", m.controller.list)
	roles.GET("/slug/:slug", m.controller.getBySlug)
	roles.GET("/:id", m.controller.getByID)
	roles.PATCH("/:id", m.controller.update)
	roles.DELETE("/:id", m.controller.delete)
}
