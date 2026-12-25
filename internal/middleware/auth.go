package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/ynvara/veltris-service/internal/jwt"
	"github.com/ynvara/veltris-service/internal/response"
)

const ContextClaimsKey = "jwt_claims"

// Auth returns an Echo middleware that enforces Bearer JWT authentication.
func Auth(jwtSvc *jwt.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return response.Error(c, http.StatusUnauthorized, "unauthorized", "missing authorization header")
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				return response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid authorization format")
			}

			claims, err := jwtSvc.ValidateToken(parts[1])
			if err != nil {
				return response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid or expired token")
			}

			c.Set(ContextClaimsKey, claims)
			return next(c)
		}
	}
}

// GetClaims extracts the authenticated *jwt.Claims from the Echo context.
func GetClaims(c *echo.Context) (*jwt.Claims, bool) {
	claims, ok := c.Get(ContextClaimsKey).(*jwt.Claims)
	return claims, ok
}
