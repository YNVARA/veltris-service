package entity

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/slug"
)

// CreateRequest represents the payload to create an entity.
type CreateRequest struct {
	Name string `json:"name"`
	Cors string `json:"cors"`
}

// Validate normalizes and validates CreateRequest fields.
func (r *CreateRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Cors = strings.TrimSpace(r.Cors)

	if r.Name == "" {
		return errors.New("name is required")
	}
	if slug.Make(r.Name) == "" {
		return errors.New("name must contain alphanumeric characters")
	}
	if r.Cors == "" {
		r.Cors = "*"
	}
	return nil
}

// UpdateRequest represents the payload to update an entity.
type UpdateRequest struct {
	Name *string `json:"name"`
	Cors *string `json:"cors"`
	Key  *string `json:"key"`
}

// Validate normalizes and validates UpdateRequest fields.
func (r *UpdateRequest) Validate() error {
	if r.Name != nil {
		name := strings.TrimSpace(*r.Name)
		if name == "" {
			return errors.New("name cannot be empty")
		}
		if slug.Make(name) == "" {
			return errors.New("name must contain alphanumeric characters")
		}
		r.Name = &name
	}

	if r.Cors != nil {
		cors := strings.TrimSpace(*r.Cors)
		if cors == "" {
			return errors.New("cors cannot be empty")
		}
		r.Cors = &cors
	}

	if r.Key != nil {
		key := strings.TrimSpace(*r.Key)
		if key == "" {
			return errors.New("key cannot be empty")
		}
		r.Key = &key
	}

	return nil
}

// Response represents the entity JSON representation.
type Response struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Cors      string    `json:"cors"`
	Key       string    `json:"key"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toResponse(e *Entity) Response {
	return Response{
		ID:        e.ID,
		Name:      e.Name,
		Slug:      e.Slug,
		Cors:      e.Cors,
		Key:       e.Key,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toResponseList(entities []Entity) []Response {
	res := make([]Response, len(entities))
	for i := range entities {
		res[i] = toResponse(&entities[i])
	}
	return res
}
