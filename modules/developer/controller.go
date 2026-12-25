package developer

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"

	"github.com/ynvara/veltris-service/internal/response"
)

type controller struct {
	service *Service
}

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

func (ctrl *controller) list(c *echo.Context) error {
	resp, code, err := ctrl.service.List(c.Request().Context())
	if err != nil {
		return response.Error(c, code, "failed to retrieve developers")
	}

	return response.OK(c, "developers retrieved", resp)
}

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
