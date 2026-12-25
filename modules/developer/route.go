package developer

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/jwt"
	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/internal/response"
)

// Module implements the developer feature module.
type Module struct {
	controller *controller
	jwtSvc     *jwt.Service
}

// NewModule creates a new developer Module.
func NewModule(db *gorm.DB, rdb *goredis.Client, jwtSvc *jwt.Service) *Module {
	repo := NewRepository(db)
	svc := NewService(repo, jwtSvc, rdb)
	return &Module{
		controller: &controller{service: svc},
		jwtSvc:     jwtSvc,
	}
}

// RegisterRoutes registers developer CRUD and authentication endpoints on the given Echo group.
func (m *Module) RegisterRoutes(g *echo.Group) {
	developers := g.Group("/developers")
	developers.POST("", m.controller.create)
	developers.GET("", m.controller.list)
	developers.GET("/:id", m.controller.getByID)
	developers.PATCH("/:id", m.controller.update)
	developers.DELETE("/:id", m.controller.delete)

	developers.POST("/register", m.controller.register)
	developers.POST("/login", m.controller.login)
	developers.POST("/refresh-token", m.controller.refreshToken)

	protected := developers.Group("", middleware.Auth(m.jwtSvc), m.rejectBlacklistedToken())
	protected.POST("/logout", m.controller.logout)
}

func (m *Module) rejectBlacklistedToken() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 {
				blacklisted, err := m.controller.service.IsTokenBlacklisted(c.Request().Context(), parts[1])
				if err != nil {
					return response.Error(c, http.StatusInternalServerError, "failed to verify session")
				}
				if blacklisted {
					return response.Error(c, http.StatusUnauthorized, "unauthorized", "token has been revoked")
				}
			}
			return next(c)
		}
	}
}
