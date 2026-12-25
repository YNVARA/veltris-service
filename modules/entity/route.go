package entity

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// Module implements the entity feature module.
type Module struct {
	controller *controller
}

// NewModule creates a new entity Module.
func NewModule(db *gorm.DB) *Module {
	repo := NewRepository(db)
	svc := NewService(repo)
	return &Module{
		controller: &controller{service: svc},
	}
}

// RegisterRoutes registers entity CRUD endpoints on the given Echo group.
func (m *Module) RegisterRoutes(g *echo.Group) {
	entities := g.Group("/entities")
	entities.POST("", m.controller.create)
	entities.GET("", m.controller.list)
	entities.GET("/slug/:slug", m.controller.getBySlug)
	entities.GET("/:id", m.controller.getByID)
	entities.PATCH("/:id", m.controller.update)
	entities.DELETE("/:id", m.controller.delete)
}
