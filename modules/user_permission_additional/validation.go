package userpermissionadditional

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// CreateRequest represents the payload to assign an additional permission to a user.
type CreateRequest struct {
	UserID       uuid.UUID `json:"user_id"`
	PermissionID uuid.UUID `json:"permission_id"`
	Create       bool      `json:"create"`
	Read         bool      `json:"read"`
	Update       bool      `json:"update"`
	Delete       bool      `json:"delete"`
}

// Validate checks CreateRequest fields.
func (r *CreateRequest) Validate() error {
	if r.UserID == uuid.Nil {
		return errors.New("user_id is required")
	}
	if r.PermissionID == uuid.Nil {
		return errors.New("permission_id is required")
	}
	return nil
}

// UpdateRequest represents the payload to update a user_permission_additional mapping.
type UpdateRequest struct {
	UserID       *uuid.UUID `json:"user_id"`
	PermissionID *uuid.UUID `json:"permission_id"`
	Create       *bool      `json:"create"`
	Read         *bool      `json:"read"`
	Update       *bool      `json:"update"`
	Delete       *bool      `json:"delete"`
}

// Validate checks UpdateRequest fields.
func (r *UpdateRequest) Validate() error {
	if r.UserID != nil && *r.UserID == uuid.Nil {
		return errors.New("user_id cannot be empty")
	}
	if r.PermissionID != nil && *r.PermissionID == uuid.Nil {
		return errors.New("permission_id cannot be empty")
	}
	return nil
}

// Response represents the user_permission_additional JSON representation.
type Response struct {
	ID           uuid.UUID `json:"id"`
	EntityID     uuid.UUID `json:"entity_id"`
	UserID       uuid.UUID `json:"user_id"`
	PermissionID uuid.UUID `json:"permission_id"`
	Create       bool      `json:"create"`
	Read         bool      `json:"read"`
	Update       bool      `json:"update"`
	Delete       bool      `json:"delete"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func toResponse(upa *UserPermissionAdditional) Response {
	return Response{
		ID:           upa.ID,
		EntityID:     upa.EntityID,
		UserID:       upa.UserID,
		PermissionID: upa.PermissionID,
		Create:       upa.Create,
		Read:         upa.Read,
		Update:       upa.Update,
		Delete:       upa.Delete,
		CreatedAt:    upa.CreatedAt,
		UpdatedAt:    upa.UpdatedAt,
	}
}

func toResponseList(list []UserPermissionAdditional) []Response {
	res := make([]Response, len(list))
	for i := range list {
		res[i] = toResponse(&list[i])
	}
	return res
}
