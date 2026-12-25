package rolepermission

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

// @Summary Create role permission
// @Tags IAM - Role Permissions
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param request body CreateRequest true "Role permission payload"
// @Success 201 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /role-permissions [post]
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
			return response.Error(c, http.StatusInternalServerError, "failed to create role permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.Created(c, "role permission created", resp)
}

// @Summary List role permissions
// @Tags IAM - Role Permissions
// @Produce json
// @Security EntityKeyAuth
// @Param role_id query string false "Filter by Role ID (UUID)"
// @Success 200 {object} response.Body{data=[]Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /role-permissions [get]
func (ctrl *controller) list(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	var roleID *uuid.UUID
	if roleIDParam := c.QueryParam("role_id"); roleIDParam != "" {
		parsed, err := uuid.Parse(roleIDParam)
		if err != nil {
			return response.Error(c, http.StatusBadRequest, "invalid role_id query parameter", err.Error())
		}
		roleID = &parsed
	}

	resp, code, err := ctrl.service.List(c.Request().Context(), ent.ID, roleID)
	if err != nil {
		return response.Error(c, code, "failed to retrieve role permissions")
	}

	return response.OK(c, "role permissions retrieved", resp)
}

// @Summary Get role permission by ID
// @Tags IAM - Role Permissions
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Role Permission ID (UUID)"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /role-permissions/{id} [get]
func (ctrl *controller) getByID(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid role permission id", err.Error())
	}

	resp, code, err := ctrl.service.GetByID(c.Request().Context(), ent.ID, id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve role permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "role permission retrieved", resp)
}

// @Summary Update role permission
// @Tags IAM - Role Permissions
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Role Permission ID (UUID)"
// @Param request body UpdateRequest true "Role permission update payload"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /role-permissions/{id} [patch]
func (ctrl *controller) update(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid role permission id", err.Error())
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
			return response.Error(c, http.StatusInternalServerError, "failed to update role permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "role permission updated", resp)
}

// @Summary Delete role permission
// @Tags IAM - Role Permissions
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Role Permission ID (UUID)"
// @Success 200 {object} response.Body
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /role-permissions/{id} [delete]
func (ctrl *controller) delete(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid role permission id", err.Error())
	}

	code, err := ctrl.service.Delete(c.Request().Context(), ent.ID, id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to delete role permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "role permission deleted", nil)
}
