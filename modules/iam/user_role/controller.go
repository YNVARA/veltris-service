package userrole

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"

	"github.com/ynvara/veltris-service/internal/middleware"
	"github.com/ynvara/veltris-service/internal/response"
)

type controller struct {
	service *Service
}

// @Summary Assign role to user
// @Tags IAM - User Roles
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param request body CreateRequest true "User role payload"
// @Success 201 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /user-roles [post]
func (ctrl *controller) create(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	var req CreateRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.Create(c.Request().Context(), ent.ID, req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to create user role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.Created(c, "user role created", resp)
}

// @Summary List user roles
// @Tags IAM - User Roles
// @Produce json
// @Security EntityKeyAuth
// @Param user_id query string false "Filter by User ID (UUID)"
// @Success 200 {object} response.Body{data=[]Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /user-roles [get]
func (ctrl *controller) list(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	var userID *uuid.UUID
	if userIDParam := c.QueryParam("user_id"); userIDParam != "" {
		parsed, err := uuid.Parse(userIDParam)
		if err != nil {
			return response.Error(c, http.StatusBadRequest, "invalid user_id query parameter", err.Error())
		}
		userID = &parsed
	}

	resp, code, err := ctrl.service.List(c.Request().Context(), ent.ID, userID)
	if err != nil {
		return response.Error(c, code, "failed to retrieve user roles")
	}

	return response.OK(c, "user roles retrieved", resp)
}

// @Summary Get user role by ID
// @Tags IAM - User Roles
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "User Role ID (UUID)"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /user-roles/{id} [get]
func (ctrl *controller) getByID(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid user role id", err.Error())
	}

	resp, code, err := ctrl.service.GetByID(c.Request().Context(), ent.ID, id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve user role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "user role retrieved", resp)
}

// @Summary Update user role
// @Tags IAM - User Roles
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "User Role ID (UUID)"
// @Param request body UpdateRequest true "User role update payload"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /user-roles/{id} [patch]
func (ctrl *controller) update(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid user role id", err.Error())
	}

	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid request body", err.Error())
	}
	if err := req.Validate(); err != nil {
		return response.Error(c, http.StatusBadRequest, "validation failed", err.Error())
	}

	resp, code, err := ctrl.service.Update(c.Request().Context(), ent.ID, id, req)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to update user role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "user role updated", resp)
}

// @Summary Delete user role
// @Tags IAM - User Roles
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "User Role ID (UUID)"
// @Success 200 {object} response.Body
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /user-roles/{id} [delete]
func (ctrl *controller) delete(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid user role id", err.Error())
	}

	code, err := ctrl.service.Delete(c.Request().Context(), ent.ID, id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to delete user role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "user role deleted", nil)
}
