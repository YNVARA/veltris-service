package role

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

// @Summary Create role
// @Tags IAM - Roles
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param request body CreateRequest true "Role payload"
// @Success 201 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /roles [post]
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
			return response.Error(c, http.StatusInternalServerError, "failed to create role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.Created(c, "role created", resp)
}

// @Summary List roles
// @Tags IAM - Roles
// @Produce json
// @Security EntityKeyAuth
// @Success 200 {object} response.Body{data=[]Response}
// @Failure 401 {object} response.Body
// @Router /roles [get]
func (ctrl *controller) list(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	resp, code, err := ctrl.service.List(c.Request().Context(), ent.ID)
	if err != nil {
		return response.Error(c, code, "failed to retrieve roles")
	}

	return response.OK(c, "roles retrieved", resp)
}

// @Summary Get role by ID
// @Tags IAM - Roles
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Role ID (UUID)"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /roles/{id} [get]
func (ctrl *controller) getByID(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid role id", err.Error())
	}

	resp, code, err := ctrl.service.GetByID(c.Request().Context(), ent.ID, id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "role retrieved", resp)
}

// @Summary Get role by slug
// @Tags IAM - Roles
// @Produce json
// @Security EntityKeyAuth
// @Param slug path string true "Role slug"
// @Success 200 {object} response.Body{data=Response}
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /roles/slug/{slug} [get]
func (ctrl *controller) getBySlug(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	resp, code, err := ctrl.service.GetBySlug(c.Request().Context(), ent.ID, c.Param("slug"))
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "role retrieved", resp)
}

// @Summary Update role
// @Tags IAM - Roles
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Role ID (UUID)"
// @Param request body UpdateRequest true "Role update payload"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /roles/{id} [patch]
func (ctrl *controller) update(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid role id", err.Error())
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
			return response.Error(c, http.StatusInternalServerError, "failed to update role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "role updated", resp)
}

// @Summary Delete role
// @Tags IAM - Roles
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Role ID (UUID)"
// @Success 200 {object} response.Body
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /roles/{id} [delete]
func (ctrl *controller) delete(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid role id", err.Error())
	}

	code, err := ctrl.service.Delete(c.Request().Context(), ent.ID, id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to delete role")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "role deleted", nil)
}
