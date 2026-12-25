package permission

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

// @Summary Create permission
// @Tags IAM - Permissions
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param request body CreateRequest true "Permission payload"
// @Success 201 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /permissions [post]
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
			return response.Error(c, http.StatusInternalServerError, "failed to create permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.Created(c, "permission created", resp)
}

// @Summary List permissions
// @Tags IAM - Permissions
// @Produce json
// @Security EntityKeyAuth
// @Success 200 {object} response.Body{data=[]Response}
// @Failure 401 {object} response.Body
// @Router /permissions [get]
func (ctrl *controller) list(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	resp, code, err := ctrl.service.List(c.Request().Context(), ent.ID)
	if err != nil {
		return response.Error(c, code, "failed to retrieve permissions")
	}

	return response.OK(c, "permissions retrieved", resp)
}

// @Summary Get permission by ID
// @Tags IAM - Permissions
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Permission ID (UUID)"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /permissions/{id} [get]
func (ctrl *controller) getByID(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid permission id", err.Error())
	}

	resp, code, err := ctrl.service.GetByID(c.Request().Context(), ent.ID, id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "permission retrieved", resp)
}

// @Summary Get permission by slug
// @Tags IAM - Permissions
// @Produce json
// @Security EntityKeyAuth
// @Param slug path string true "Permission slug"
// @Success 200 {object} response.Body{data=Response}
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /permissions/slug/{slug} [get]
func (ctrl *controller) getBySlug(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	resp, code, err := ctrl.service.GetBySlug(c.Request().Context(), ent.ID, c.Param("slug"))
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "permission retrieved", resp)
}

// @Summary Update permission
// @Tags IAM - Permissions
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Permission ID (UUID)"
// @Param request body UpdateRequest true "Permission update payload"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /permissions/{id} [patch]
func (ctrl *controller) update(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid permission id", err.Error())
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
			return response.Error(c, http.StatusInternalServerError, "failed to update permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "permission updated", resp)
}

// @Summary Delete permission
// @Tags IAM - Permissions
// @Produce json
// @Security EntityKeyAuth
// @Param id path string true "Permission ID (UUID)"
// @Success 200 {object} response.Body
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /permissions/{id} [delete]
func (ctrl *controller) delete(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid permission id", err.Error())
	}

	code, err := ctrl.service.Delete(c.Request().Context(), ent.ID, id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to delete permission")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "permission deleted", nil)
}
