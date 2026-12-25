package entity

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"

	"github.com/ynvara/veltris-service/internal/response"
)

type controller struct {
	service *Service
}

// @Summary Create entity
// @Tags Entities
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Entity payload"
// @Success 201 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 500 {object} response.Body
// @Router /entities [post]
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
			return response.Error(c, http.StatusInternalServerError, "failed to create entity")
		}
		return response.Error(c, code, err.Error())
	}

	return response.Created(c, "entity created", resp)
}

// @Summary List entities
// @Tags Entities
// @Produce json
// @Success 200 {object} response.Body{data=[]Response}
// @Failure 500 {object} response.Body
// @Router /entities [get]
func (ctrl *controller) list(c *echo.Context) error {
	resp, code, err := ctrl.service.List(c.Request().Context())
	if err != nil {
		return response.Error(c, code, "failed to retrieve entities")
	}

	return response.OK(c, "entities retrieved", resp)
}

// @Summary Get entity by ID
// @Tags Entities
// @Produce json
// @Param id path string true "Entity ID (UUID)"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /entities/{id} [get]
func (ctrl *controller) getByID(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid entity id", err.Error())
	}

	resp, code, err := ctrl.service.GetByID(c.Request().Context(), id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve entity")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "entity retrieved", resp)
}

// @Summary Get entity by slug
// @Tags Entities
// @Produce json
// @Param slug path string true "Entity slug"
// @Success 200 {object} response.Body{data=Response}
// @Failure 404 {object} response.Body
// @Router /entities/slug/{slug} [get]
func (ctrl *controller) getBySlug(c *echo.Context) error {
	resp, code, err := ctrl.service.GetBySlug(c.Request().Context(), c.Param("slug"))
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to retrieve entity")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "entity retrieved", resp)
}

// @Summary Update entity
// @Tags Entities
// @Accept json
// @Produce json
// @Param id path string true "Entity ID (UUID)"
// @Param request body UpdateRequest true "Entity update payload"
// @Success 200 {object} response.Body{data=Response}
// @Failure 400 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /entities/{id} [patch]
func (ctrl *controller) update(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid entity id", err.Error())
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
			return response.Error(c, http.StatusInternalServerError, "failed to update entity")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "entity updated", resp)
}

// @Summary Delete entity
// @Tags Entities
// @Produce json
// @Param id path string true "Entity ID (UUID)"
// @Success 200 {object} response.Body
// @Failure 400 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /entities/{id} [delete]
func (ctrl *controller) delete(c *echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.Error(c, http.StatusBadRequest, "invalid entity id", err.Error())
	}

	code, err := ctrl.service.Delete(c.Request().Context(), id)
	if err != nil {
		if code == http.StatusInternalServerError {
			return response.Error(c, http.StatusInternalServerError, "failed to delete entity")
		}
		return response.Error(c, code, err.Error())
	}

	return response.OK(c, "entity deleted", nil)
}
