package health

import (
	"github.com/labstack/echo/v5"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Module implements the health check feature module.
type Module struct {
	handler *handler
}

// NewModule creates a new health Module.
func NewModule(appName, appEnv string, db *gorm.DB, rdb *goredis.Client) *Module {
	return &Module{
		handler: &handler{
			appName: appName,
			appEnv:  appEnv,
			db:      db,
			rdb:     rdb,
		},
	}
}

// RegisterRoutes registers health endpoints on the given Echo group.
func (m *Module) RegisterRoutes(g *echo.Group) {
	g.GET("/health", m.handler.check)
}
