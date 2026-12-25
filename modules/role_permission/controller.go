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
