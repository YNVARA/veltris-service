package entity

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/slug"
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
	generatedSlug := slug.Make(req.Name)
	if _, err := s.repo.FindBySlug(ctx, generatedSlug); err == nil {
		return nil, http.StatusConflict, errors.New("slug already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	key, err := s.generateUniqueKey(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	ent := &Entity{
		Name: req.Name,
		Slug: generatedSlug,
		Cors: req.Cors,
		Key:  key,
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
		newSlug := slug.Make(*req.Name)
		if newSlug != ent.Slug {
			if _, err := s.repo.FindBySlug(ctx, newSlug); err == nil {
				return nil, http.StatusConflict, errors.New("slug already exists")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		ent.Name = *req.Name
		ent.Slug = newSlug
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

func (s *Service) generateUniqueKey(ctx context.Context) (string, error) {
	for range 5 {
		buf := make([]byte, 16)
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		key := "ent_" + hex.EncodeToString(buf)

		if _, err := s.repo.FindByKey(ctx, key); errors.Is(err, gorm.ErrRecordNotFound) {
			return key, nil
		} else if err != nil {
			return "", err
		}
	}
	return "", errors.New("failed to generate unique entity key")
}
