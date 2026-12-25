package userpermissionadditional

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/user"
)

// Service contains business logic for managing user_permission_additional within an entity.
type Service struct {
	repo     *Repository
	userRepo *user.Repository
	permRepo *permission.Repository
}

// NewService creates a new user_permission_additional Service.
func NewService(repo *Repository, userRepo *user.Repository, permRepo *permission.Repository) *Service {
	return &Service{
		repo:     repo,
		userRepo: userRepo,
		permRepo: permRepo,
	}
}

func (s *Service) Create(ctx context.Context, entityID uuid.UUID, req CreateRequest) (*Response, int, error) {
	if _, err := s.userRepo.FindByEntityAndID(ctx, entityID, req.UserID); errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("user not found in this entity")
	} else if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if _, err := s.permRepo.FindByEntityAndID(ctx, entityID, req.PermissionID); errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("permission not found in this entity")
	} else if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if _, err := s.repo.FindByEntityUserAndPermission(ctx, entityID, req.UserID, req.PermissionID); err == nil {
		return nil, http.StatusConflict, errors.New("user permission additional already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	upa := &UserPermissionAdditional{
		EntityID:     entityID,
		UserID:       req.UserID,
		PermissionID: req.PermissionID,
		Create:       req.Create,
		Read:         req.Read,
		Update:       req.Update,
		Delete:       req.Delete,
	}

	if err := s.repo.Create(ctx, upa); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(upa)
	return &resp, http.StatusCreated, nil
}

func (s *Service) List(ctx context.Context, entityID uuid.UUID, userID *uuid.UUID) ([]Response, int, error) {
	list, err := s.repo.FindAllByEntity(ctx, entityID, userID)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return toResponseList(list), http.StatusOK, nil
}

func (s *Service) GetByID(ctx context.Context, entityID, id uuid.UUID) (*Response, int, error) {
	upa, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("user permission additional not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(upa)
	return &resp, http.StatusOK, nil
}

func (s *Service) Update(ctx context.Context, entityID, id uuid.UUID, req UpdateRequest) (*Response, int, error) {
	upa, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("user permission additional not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	newUserID := upa.UserID
	if req.UserID != nil {
		if _, err := s.userRepo.FindByEntityAndID(ctx, entityID, *req.UserID); errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("user not found in this entity")
		} else if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		newUserID = *req.UserID
	}

	newPermID := upa.PermissionID
	if req.PermissionID != nil {
		if _, err := s.permRepo.FindByEntityAndID(ctx, entityID, *req.PermissionID); errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("permission not found in this entity")
		} else if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		newPermID = *req.PermissionID
	}

	if newUserID != upa.UserID || newPermID != upa.PermissionID {
		if _, err := s.repo.FindByEntityUserAndPermission(ctx, entityID, newUserID, newPermID); err == nil {
			return nil, http.StatusConflict, errors.New("user permission additional already exists in this entity")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusInternalServerError, err
		}
	}

	upa.UserID = newUserID
	upa.PermissionID = newPermID

	if req.Create != nil {
		upa.Create = *req.Create
	}
	if req.Read != nil {
		upa.Read = *req.Read
	}
	if req.Update != nil {
		upa.Update = *req.Update
	}
	if req.Delete != nil {
		upa.Delete = *req.Delete
	}

	if err := s.repo.Update(ctx, upa); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(upa)
	return &resp, http.StatusOK, nil
}

func (s *Service) Delete(ctx context.Context, entityID, id uuid.UUID) (int, error) {
	err := s.repo.DeleteByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, errors.New("user permission additional not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
