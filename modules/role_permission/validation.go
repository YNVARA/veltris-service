package rolepermission

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// CreateRequest represents the payload to assign a permission to a role.
type CreateRequest struct {
	RoleID       uuid.UUID `json:"role_id"`
	PermissionID uuid.UUID `json:"permission_id"`
	Create       bool      `json:"create"`
	Read         bool      `json:"read"`
	Update       bool      `json:"update"`
	Delete       bool      `json:"delete"`
}

// Validate checks CreateRequest fields.
func (r *CreateRequest) Validate() error {
	if r.RoleID == uuid.Nil {
		return errors.New("role_id is required")
	}
	if r.PermissionID == uuid.Nil {
		return errors.New("permission_id is required")
	}
	return nil
}

// UpdateRequest represents the payload to update a role_permission mapping.
type UpdateRequest struct {
	RoleID       *uuid.UUID `json:"role_id"`
	PermissionID *uuid.UUID `json:"permission_id"`
	Create       *bool      `json:"create"`
	Read         *bool      `json:"read"`
	Update       *bool      `json:"update"`
	Delete       *bool      `json:"delete"`
}

// Validate checks UpdateRequest fields.
func (r *UpdateRequest) Validate() error {
	if r.RoleID != nil && *r.RoleID == uuid.Nil {
		return errors.New("role_id cannot be empty")
	}
	if r.PermissionID != nil && *r.PermissionID == uuid.Nil {
		return errors.New("permission_id cannot be empty")
	}
	return nil
}

// Response represents the role_permission JSON representation.
type Response struct {
	ID           uuid.UUID `json:"id"`
	EntityID     uuid.UUID `json:"entity_id"`
	RoleID       uuid.UUID `json:"role_id"`
	PermissionID uuid.UUID `json:"permission_id"`
	Create       bool      `json:"create"`
	Read         bool      `json:"read"`
	Update       bool      `json:"update"`
	Delete       bool      `json:"delete"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func toResponse(rp *RolePermission) Response {
	return Response{
		ID:           rp.ID,
		EntityID:     rp.EntityID,
		RoleID:       rp.RoleID,
		PermissionID: rp.PermissionID,
		Create:       rp.Create,
		Read:         rp.Read,
		Update:       rp.Update,
		Delete:       rp.Delete,
		CreatedAt:    rp.CreatedAt,
		UpdatedAt:    rp.UpdatedAt,
	}
}

func toResponseList(list []RolePermission) []Response {
	res := make([]Response, len(list))
	for i := range list {
		res[i] = toResponse(&list[i])
	}
	return res
}
