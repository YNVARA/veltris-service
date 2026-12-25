package developer

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/password"
)

// Service contains business logic for managing developers.
type Service struct {
	repo *Repository
}

// NewService creates a new developer Service.
func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Response, int, error) {
	if _, err := s.repo.FindByEmail(ctx, req.Email); err == nil {
		return nil, http.StatusConflict, errors.New("email already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	dev := &Developer{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
	}

	if err := s.repo.Create(ctx, dev); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(dev)
	return &resp, http.StatusCreated, nil
}

func (s *Service) List(ctx context.Context) ([]Response, int, error) {
	devs, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return toResponseList(devs), http.StatusOK, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Response, int, error) {
	dev, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("developer not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(dev)
	return &resp, http.StatusOK, nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (*Response, int, error) {
	dev, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("developer not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if req.Name != nil {
		dev.Name = *req.Name
	}

	if req.Email != nil {
		if *req.Email != dev.Email {
			if _, err := s.repo.FindByEmail(ctx, *req.Email); err == nil {
				return nil, http.StatusConflict, errors.New("email already exists")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		dev.Email = *req.Email
	}

	if req.Password != nil {
		hash, err := password.Hash(*req.Password)
		if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		dev.PasswordHash = hash
	}

	if err := s.repo.Update(ctx, dev); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(dev)
	return &resp, http.StatusOK, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) (int, error) {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, errors.New("developer not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
