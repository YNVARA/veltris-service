package developer

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// Module implements the developer feature module.
type Module struct {
	controller *controller
}

// NewModule creates a new developer Module.
func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	svc := NewService(repo)
	return &Module{
		controller: &controller{service: svc},
	}
}

// RegisterRoutes registers developer CRUD endpoints on the given Echo group.
func (m *Module) RegisterRoutes(g *echo.Group) {
	developers := g.Group("/developers")
	developers.POST("", m.controller.create)
	developers.GET("", m.controller.list)
	developers.GET("/:id", m.controller.getByID)
	developers.PATCH("/:id", m.controller.update)
	developers.DELETE("/:id", m.controller.delete)
}
