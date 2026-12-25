package permission

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/slug"
)

// Service contains business logic for managing permissions within an entity.
type Service struct {
	repo *Repository
}

// NewService creates a new permission Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, entityID uuid.UUID, req CreateRequest) (*Response, int, error) {
	if _, err := s.repo.FindByEntityAndPermission(ctx, entityID, req.Permission); err == nil {
		return nil, http.StatusConflict, errors.New("permission already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	generatedSlug := slug.Make(req.Permission)
	if _, err := s.repo.FindByEntityAndSlug(ctx, entityID, generatedSlug); err == nil {
		return nil, http.StatusConflict, errors.New("permission slug already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	if req.ParentID != nil {
		if _, err := s.repo.FindByEntityAndID(ctx, entityID, *req.ParentID); errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("parent permission not found in this entity")
		} else if err != nil {
			return nil, http.StatusInternalServerError, err
		}
	}

	p := &Permission{
		EntityID:   entityID,
		Permission: req.Permission,
		Slug:       generatedSlug,
		ParentID:   req.ParentID,
	}

	if err := s.repo.Create(ctx, p); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(p)
	return &resp, http.StatusCreated, nil
}

func (s *Service) List(ctx context.Context, entityID uuid.UUID) ([]Response, int, error) {
	permissions, err := s.repo.FindAllByEntity(ctx, entityID)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return toResponseList(permissions), http.StatusOK, nil
}

func (s *Service) GetByID(ctx context.Context, entityID, id uuid.UUID) (*Response, int, error) {
	p, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("permission not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(p)
	return &resp, http.StatusOK, nil
}

func (s *Service) GetBySlug(ctx context.Context, entityID uuid.UUID, sSlug string) (*Response, int, error) {
	p, err := s.repo.FindByEntityAndSlug(ctx, entityID, sSlug)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("permission not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(p)
	return &resp, http.StatusOK, nil
}

func (s *Service) Update(ctx context.Context, entityID, id uuid.UUID, req UpdateRequest) (*Response, int, error) {
	p, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("permission not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if req.Permission != nil {
		if *req.Permission != p.Permission {
			if _, err := s.repo.FindByEntityAndPermission(ctx, entityID, *req.Permission); err == nil {
				return nil, http.StatusConflict, errors.New("permission already exists in this entity")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		newSlug := slug.Make(*req.Permission)
		if newSlug != p.Slug {
			if _, err := s.repo.FindByEntityAndSlug(ctx, entityID, newSlug); err == nil {
				return nil, http.StatusConflict, errors.New("permission slug already exists in this entity")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		p.Permission = *req.Permission
		p.Slug = newSlug
	}

	if req.ParentID != nil {
		if *req.ParentID == id {
			return nil, http.StatusBadRequest, errors.New("permission cannot be its own parent")
		}
		if _, err := s.repo.FindByEntityAndID(ctx, entityID, *req.ParentID); errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("parent permission not found in this entity")
		} else if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		p.ParentID = req.ParentID
	}

	if err := s.repo.Update(ctx, p); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(p)
	return &resp, http.StatusOK, nil
}

func (s *Service) Delete(ctx context.Context, entityID, id uuid.UUID) (int, error) {
	err := s.repo.DeleteByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, errors.New("permission not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
