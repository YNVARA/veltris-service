package developer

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

// @Summary Create developer
// @Tags Developers
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Developer payload"
// @Success 201 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 500 {object} response.Body
// @Router /developers [post]
func (ctrl *controller) create(c *echo.Context) error {
	var req CreateRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.Create(c.Request().Context(), req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to create developer")
		}
		return response.Error(c, code, err.Error())
	}

	return response.Created(c, "developer created", resp)
}

// @Summary List developers
// @Tags Developers
// @Produce json
// @Success 200 {object} response.Body{data=[]Response}
// @Failure 500 {object} response.Body
// @Router /developers [get]
func (ctrl *controller) list(c *echo.Context) error {
	resp, code, err := ctrl.service.List(c.Request().Context())
	if err != nil {
		return response.Error(c, code, "failed to retrieve developers")
	}

	return response.OK(c, "developers retrieved", resp)
}

// @Summary Get developer by ID
// @Tags Developers
// @Produce json
// @Param id path string true "Developer ID (UUID)"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /developers/{id} [get]
func (ctrl *controller) getByID(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid developer id", err.Error())
	}

	resp, code, err := ctrl.service.GetByID(c.Request().Context(), id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve developer")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "developer retrieved", resp)
}

// @Summary Update developer
// @Tags Developers
// @Accept json
// @Produce json
// @Param id path string true "Developer ID (UUID)"
// @Param request body UpdateRequest true "Developer update payload"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /developers/{id} [patch]
func (ctrl *controller) update(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid developer id", err.Error())
	}

	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.Update(c.Request().Context(), id, req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to update developer")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "developer updated", resp)
}

// @Summary Delete developer
// @Tags Developers
// @Produce json
// @Param id path string true "Developer ID (UUID)"
// @Success 200 {object} response.Body
// @Failure 400 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /developers/{id} [delete]
func (ctrl *controller) delete(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid developer id", err.Error())
	}

	code, err := ctrl.service.Delete(c.Request().Context(), id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to delete developer")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "developer deleted", nil)
}

func (ctrl *controller) register(c *echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.Register(c.Request().Context(), req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to register developer")
		}
		return response.Error(c, code, err.Error())
	}

	return response.Created(c, "developer registered", resp)
}

func (ctrl *controller) login(c *echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.Login(c.Request().Context(), req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to login")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "login successful", resp)
}

func (ctrl *controller) refreshToken(c *echo.Context) error {
	var req RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.RefreshToken(c.Request().Context(), req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to refresh token")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "token refreshed", resp)
}

func (ctrl *controller) logout(c *echo.Context) error {
	claims, _ := middleware.GetClaims(c)

	var req LogoutRequest
	_ = c.Bind(&req)

	accessToken := strings.TrimSpace(strings.TrimPrefix(c.Request().Header.Get("Authorization"), "Bearer "))

	code, err := ctrl.service.Logout(c.Request().Context(), accessToken, claims, strings.TrimSpace(req.RefreshToken))
	if err != nil {
		return response.Error(c, code, "failed to logout")
	}

	return response.OK(c, "logout successful", nil)
}
