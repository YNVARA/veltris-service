package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/response"
	"github.com/ynvara/veltris-service/modules/entity"
)

const ContextEntityKey = "resolved_entity"

// RequireEntityKey validates the X-Entity-Key header against the entities table
// and stores the resolved *entity.Entity in the Echo context.
func RequireEntityKey(entityRepo *entity.Repository) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			entityKey := strings.TrimSpace(c.Request().Header.Get("X-Entity-Key"))
			if entityKey == "" {
				return response.Error(c, http.StatusBadRequest, "missing X-Entity-Key header")
			}

			ent, err := entityRepo.FindByKey(c.Request().Context(), entityKey)
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.Error(c, http.StatusNotFound, "entity not found")
			}
			if err != nil {
				return response.Error(c, http.StatusInternalServerError, "failed to verify entity key")
			}

			c.Set(ContextEntityKey, ent)
			return next(c)
		}
	}
}

// GetEntity extracts the resolved *entity.Entity from the Echo context.
func GetEntity(c *echo.Context) (*entity.Entity, bool) {
	ent, ok := c.Get(ContextEntityKey).(*entity.Entity)
	return ent, ok
}
