package role

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/slug"
)

// Service contains business logic for managing roles within an entity.
type Service struct {
	repo *Repository
}

// NewService creates a new role Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, entityID uuid.UUID, req CreateRequest) (*Response, int, error) {
	if _, err := s.repo.FindByEntityAndRole(ctx, entityID, req.Role); err == nil {
		return nil, http.StatusConflict, errors.New("role already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	generatedSlug := slug.Make(req.Role)
	if _, err := s.repo.FindByEntityAndSlug(ctx, entityID, generatedSlug); err == nil {
		return nil, http.StatusConflict, errors.New("role slug already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	r := &Role{
		EntityID: entityID,
		Role:     req.Role,
		Slug:     generatedSlug,
	}

	if err := s.repo.Create(ctx, r); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(r)
	return &resp, http.StatusCreated, nil
}

func (s *Service) List(ctx context.Context, entityID uuid.UUID) ([]Response, int, error) {
	roles, err := s.repo.FindAllByEntity(ctx, entityID)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return toResponseList(roles), http.StatusOK, nil
}

func (s *Service) GetByID(ctx context.Context, entityID, id uuid.UUID) (*Response, int, error) {
	r, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("role not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(r)
	return &resp, http.StatusOK, nil
}

func (s *Service) GetBySlug(ctx context.Context, entityID uuid.UUID, sSlug string) (*Response, int, error) {
	r, err := s.repo.FindByEntityAndSlug(ctx, entityID, sSlug)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("role not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(r)
	return &resp, http.StatusOK, nil
}

func (s *Service) Update(ctx context.Context, entityID, id uuid.UUID, req UpdateRequest) (*Response, int, error) {
	r, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("role not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if req.Role != nil {
		if *req.Role != r.Role {
			if _, err := s.repo.FindByEntityAndRole(ctx, entityID, *req.Role); err == nil {
				return nil, http.StatusConflict, errors.New("role already exists in this entity")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		newSlug := slug.Make(*req.Role)
		if newSlug != r.Slug {
			if _, err := s.repo.FindByEntityAndSlug(ctx, entityID, newSlug); err == nil {
				return nil, http.StatusConflict, errors.New("role slug already exists in this entity")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		r.Role = *req.Role
		r.Slug = newSlug
	}

	if err := s.repo.Update(ctx, r); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(r)
	return &resp, http.StatusOK, nil
}

func (s *Service) Delete(ctx context.Context, entityID, id uuid.UUID) (int, error) {
	err := s.repo.DeleteByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, errors.New("role not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
