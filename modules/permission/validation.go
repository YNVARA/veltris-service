package permission

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/slug"
)

// CreateRequest represents the payload to create a permission.
type CreateRequest struct {
	Permission string     `json:"permission"`
	Slug       string     `json:"slug"`
	ParentID   *uuid.UUID `json:"parent_id"`
}

// Validate normalizes and validates CreateRequest fields.
func (r *CreateRequest) Validate() error {
	r.Permission = strings.TrimSpace(r.Permission)
	if r.Permission == "" {
		return errors.New("permission is required")
	}
	if strings.TrimSpace(r.Slug) == "" {
		r.Slug = slug.Make(r.Permission)
	} else {
		r.Slug = slug.Make(r.Slug)
	}
	if r.Slug == "" {
		return errors.New("slug is required")
	}
	return nil
}

// UpdateRequest represents the payload to update a permission.
type UpdateRequest struct {
	Permission *string    `json:"permission"`
	Slug       *string    `json:"slug"`
	ParentID   *uuid.UUID `json:"parent_id"`
}

// Validate normalizes and validates UpdateRequest fields.
func (r *UpdateRequest) Validate() error {
	if r.Permission != nil {
		permName := strings.TrimSpace(*r.Permission)
		if permName == "" {
			return errors.New("permission cannot be empty")
		}
		r.Permission = &permName
	}
	if r.Slug != nil {
		s := slug.Make(*r.Slug)
		if s == "" {
			return errors.New("slug cannot be empty")
		}
		r.Slug = &s
	}
	return nil
}

// Response represents the permission JSON representation.
type Response struct {
	ID         uuid.UUID  `json:"id"`
	EntityID   uuid.UUID  `json:"entity_id"`
	Permission string     `json:"permission"`
	Slug       string     `json:"slug"`
	ParentID   *uuid.UUID `json:"parent_id"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func toResponse(p *Permission) Response {
	return Response{
		ID:         p.ID,
		EntityID:   p.EntityID,
		Permission: p.Permission,
		Slug:       p.Slug,
		ParentID:   p.ParentID,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}

func toResponseList(permissions []Permission) []Response {
	res := make([]Response, len(permissions))
	for i := range permissions {
		res[i] = toResponse(&permissions[i])
	}
	return res
}
