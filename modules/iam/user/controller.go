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

// @Summary Register user
// @Tags IAM - Users
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param request body RegisterRequest true "Register payload"
// @Success 201 {object} response.Body{data=UserResponse}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /users/register [post]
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

// @Summary Login user
// @Tags IAM - Users
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param request body LoginRequest true "Login payload"
// @Success 200 {object} response.Body{data=AuthResponse}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /users/login [post]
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

// @Summary Get current user profile
// @Tags IAM - Users
// @Produce json
// @Security EntityKeyAuth
// @Security BearerAuth
// @Success 200 {object} response.Body{data=UserResponse}
// @Failure 401 {object} response.Body
// @Router /users/me [get]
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

// @Summary Get user by slug
// @Tags IAM - Users
// @Produce json
// @Security EntityKeyAuth
// @Param slug path string true "User slug"
// @Success 200 {object} response.Body{data=UserResponse}
// @Failure 401 {object} response.Body
// @Failure 404 {object} response.Body
// @Router /users/slug/{slug} [get]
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

// @Summary List users
// @Tags IAM - Users
// @Produce json
// @Security EntityKeyAuth
// @Success 200 {object} response.Body{data=[]UserResponse}
// @Failure 401 {object} response.Body
// @Router /users [get]
func (ctrl *controller) list(c *echo.Context) error {
	ent, ok := middleware.GetEntity(c)
	if !ok {
		return response.Error(c, http.StatusUnauthorized, "invalid entity context")
	}

	resp, code, err := ctrl.service.List(c.Request().Context(), ent.ID)
	if err != nil {
		return response.Error(c, code, "failed to retrieve users")
	}

	return response.OK(c, "users retrieved", resp)
}

// @Summary Refresh access token
// @Tags IAM - Users
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Param request body RefreshTokenRequest true "Refresh token payload"
// @Success 200 {object} response.Body{data=AuthResponse}
// @Failure 400 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /users/refresh-token [post]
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

// @Summary Logout user
// @Tags IAM - Users
// @Accept json
// @Produce json
// @Security EntityKeyAuth
// @Security BearerAuth
// @Param request body LogoutRequest false "Optional refresh token to revoke"
// @Success 200 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /users/logout [post]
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
