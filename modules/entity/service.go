package entity

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Service contains business logic for managing entities.
type Service struct {
	repo *Repository
}

// NewService creates a new entity Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Response, int, error) {
	if _, err := s.repo.FindBySlug(ctx, req.Slug); err == nil {
		return nil, http.StatusConflict, errors.New("slug already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	if _, err := s.repo.FindByKey(ctx, req.Key); err == nil {
		return nil, http.StatusConflict, errors.New("key already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	ent := &Entity{
		Name: req.Name,
		Slug: req.Slug,
		Cors: req.Cors,
		Key:  req.Key,
	}

	if err := s.repo.Create(ctx, ent); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(ent)
	return &resp, http.StatusCreated, nil
}

func (s *Service) List(ctx context.Context) ([]Response, int, error) {
	entities, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return toResponseList(entities), http.StatusOK, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Response, int, error) {
	ent, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("entity not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(ent)
	return &resp, http.StatusOK, nil
}

func (s *Service) GetBySlug(ctx context.Context, sSlug string) (*Response, int, error) {
	ent, err := s.repo.FindBySlug(ctx, sSlug)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("entity not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(ent)
	return &resp, http.StatusOK, nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (*Response, int, error) {
	ent, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("entity not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if req.Name != nil {
		ent.Name = *req.Name
	}

	if req.Slug != nil {
		if *req.Slug != ent.Slug {
			if _, err := s.repo.FindBySlug(ctx, *req.Slug); err == nil {
				return nil, http.StatusConflict, errors.New("slug already exists")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		ent.Slug = *req.Slug
	}

	if req.Cors != nil {
		ent.Cors = *req.Cors
	}

	if req.Key != nil {
		if *req.Key != ent.Key {
			if _, err := s.repo.FindByKey(ctx, *req.Key); err == nil {
				return nil, http.StatusConflict, errors.New("key already exists")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		ent.Key = *req.Key
	}

	if err := s.repo.Update(ctx, ent); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(ent)
	return &resp, http.StatusOK, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) (int, error) {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, errors.New("entity not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
