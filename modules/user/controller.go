package user

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"

	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/internal/response"
)

type controller struct {
	service *Service
}

func (ctrl *controller) register(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.Register(c.Request().Context(), ent.ID, req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to register user")
		}
		return response.Error(c, code, err.Error())
	}

	return response.Created(c, "user registered", resp)
}

func (ctrl *controller) login(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.Login(c.Request().Context(), ent.ID, req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to login")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "login successful", resp)
}

func (ctrl *controller) me(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	claims, ok := middleware.GetClaims(c)
	if !ok || claims.Role != ent.ID.String() {
		return response.Error(c, http.StatusUnauthorized, "unauthorized", "token does not belong to this entity")
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid user id in token")
	}

	resp, code, err := ctrl.service.Me(c.Request().Context(), ent.ID, userID)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve user profile")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "user profile retrieved", resp)
}

func (ctrl *controller) getBySlug(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	resp, code, err := ctrl.service.GetBySlug(c.Request().Context(), ent.ID, c.Param("slug"))
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve user")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "user retrieved", resp)
}

func (ctrl *controller) refreshToken(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	var req RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.RefreshToken(c.Request().Context(), ent.ID, req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to refresh token")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "token refreshed", resp)
}

func (ctrl *controller) logout(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	claims, ok := middleware.GetClaims(c)
	if !ok || claims.Role != ent.ID.String() {
		return response.Error(c, http.StatusUnauthorized, "unauthorized", "token does not belong to this entity")
	}

	var req LogoutRequest
	_ = c.Bind(&req)

	accessToken := strings.TrimSpace(strings.TrimPrefix(c.Request().Header.Get("Authorization"), "Bearer "))

	code, err := ctrl.service.Logout(c.Request().Context(), ent.ID, accessToken, claims, strings.TrimSpace(req.RefreshToken))
	if err != nil {
		return response.Error(c, code, "failed to logout")
	}

	return response.OK(c, "logout successful", nil)
}
