package userrole

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// CreateRequest represents the payload to assign a role to a user.
type CreateRequest struct {
	UserID uuid.UUID `json:"user_id"`
	RoleID uuid.UUID `json:"role_id"`
}

// Validate checks CreateRequest fields.
func (r *CreateRequest) Validate() error {
	if r.UserID == uuid.Nil {
		return errors.New("user_id is required")
	}
	if r.RoleID == uuid.Nil {
		return errors.New("role_id is required")
	}
	return nil
}

// UpdateRequest represents the payload to update a user_role mapping.
type UpdateRequest struct {
	UserID *uuid.UUID `json:"user_id"`
	RoleID *uuid.UUID `json:"role_id"`
}

// Validate checks UpdateRequest fields.
func (r *UpdateRequest) Validate() error {
	if r.UserID != nil && *r.UserID == uuid.Nil {
		return errors.New("user_id cannot be empty")
	}
	if r.RoleID != nil && *r.RoleID == uuid.Nil {
		return errors.New("role_id cannot be empty")
	}
	return nil
}

// Response represents the user_role JSON representation.
type Response struct {
	ID        uuid.UUID `json:"id"`
	EntityID  uuid.UUID `json:"entity_id"`
	UserID    uuid.UUID `json:"user_id"`
	RoleID    uuid.UUID `json:"role_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toResponse(ur *UserRole) Response {
	return Response{
		ID:        ur.ID,
		EntityID:  ur.EntityID,
		UserID:    ur.UserID,
		RoleID:    ur.RoleID,
		CreatedAt: ur.CreatedAt,
		UpdatedAt: ur.UpdatedAt,
	}
}

func toResponseList(list []UserRole) []Response {
	res := make([]Response, len(list))
	for i := range list {
		res[i] = toResponse(&list[i])
	}
	return res
}
