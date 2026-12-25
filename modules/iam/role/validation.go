package role

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/slug"
)

// CreateRequest represents the payload to create a role.
type CreateRequest struct {
	Role string `json:"role"`
}

// Validate normalizes and validates CreateRequest fields.
func (r *CreateRequest) Validate() error {
	r.Role = strings.TrimSpace(r.Role)
	if r.Role == "" {
		return errors.New("role is required")
	}
	if slug.Make(r.Role) == "" {
		return errors.New("role must contain alphanumeric characters")
	}
	return nil
}

// UpdateRequest represents the payload to update a role.
type UpdateRequest struct {
	Role *string `json:"role"`
}

// Validate normalizes and validates UpdateRequest fields.
func (r *UpdateRequest) Validate() error {
	if r.Role != nil {
		roleName := strings.TrimSpace(*r.Role)
		if roleName == "" {
			return errors.New("role cannot be empty")
		}
		if slug.Make(roleName) == "" {
			return errors.New("role must contain alphanumeric characters")
		}
		r.Role = &roleName
	}
	return nil
}

// Response represents the role JSON representation.
type Response struct {
	ID        uuid.UUID `json:"id"`
	EntityID  uuid.UUID `json:"entity_id"`
	Role      string    `json:"role"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toResponse(r *Role) Response {
	return Response{
		ID:        r.ID,
		EntityID:  r.EntityID,
		Role:      r.Role,
		Slug:      r.Slug,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

func toResponseList(roles []Role) []Response {
	res := make([]Response, len(roles))
	for i := range roles {
		res[i] = toResponse(&roles[i])
	}
	return res
}
