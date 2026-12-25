package user

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/jwt"
	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/internal/response"
	"github.com/ynvara/veltris-service/modules/entity"
)

// Module implements the user authentication and profile feature module.
type Module struct {
	controller *controller
	entityRepo *entity.Repository
	jwtSvc     *jwt.Service
}

// NewModule creates a new user Module.
func NewModule(db *gorm.DB, rdb *goredis.Client, jwtSvc *jwt.Service) *Module {
	repo := NewRepository(db)
	svc := NewService(repo, jwtSvc, rdb)
	return &Module{
		controller: &controller{service: svc},
		entityRepo: entity.NewRepository(db),
		jwtSvc:     jwtSvc,
	}
}

// RegisterRoutes registers user endpoints on the given Echo group.
// Every endpoint requires a valid X-Entity-Key header.
func (m *Module) RegisterRoutes(g *echo.Group) {
	users := g.Group("/users", m.requireEntityKey())

	users.POST("/register", m.controller.register)
	users.POST("/login", m.controller.login)
	users.POST("/refresh-token", m.controller.refreshToken)

	protected := users.Group("", middleware.Auth(m.jwtSvc), m.rejectBlacklistedToken())
	protected.GET("/me", m.controller.me)
	protected.POST("/logout", m.controller.logout)
}

func (m *Module) requireEntityKey() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			entityKey := strings.TrimSpace(c.Request().Header.Get("X-Entity-Key"))
			if entityKey == "" {
				return response.Error(c, http.StatusBadRequest, "missing X-Entity-Key header")
			}

			ent, err := m.entityRepo.FindByKey(c.Request().Context(), entityKey)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Error(c, http.StatusNotFound, "entity not found")
			}
			if err != nil {
				return response.Error(c, http.StatusInternalServerError, "failed to verify entity key")
			}

			c.Set(contextEntityKey, ent)
			return next(c)
		}
	}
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
