package userrole

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/modules/iam/role"
	"github.com/ynvara/veltris-service/modules/iam/user"
)

// Service contains business logic for managing user_roles within an entity.
type Service struct {
	repo     *Repository
	userRepo *user.Repository
	roleRepo *role.Repository
}

// NewService creates a new user_role Service.
func NewService(repo *Repository, userRepo *user.Repository, roleRepo *role.Repository) *Service {
	return &Service{
		repo:     repo,
		userRepo: userRepo,
		roleRepo: roleRepo,
	}
}

func (s *Service) Create(ctx context.Context, entityID uuid.UUID, req CreateRequest) (*Response, int, error) {
	if _, err := s.userRepo.FindByEntityAndID(ctx, entityID, req.UserID); errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("user not found in this entity")
	} else if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if _, err := s.roleRepo.FindByEntityAndID(ctx, entityID, req.RoleID); errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("role not found in this entity")
	} else if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if _, err := s.repo.FindByEntityUserAndRole(ctx, entityID, req.UserID, req.RoleID); err == nil {
		return nil, http.StatusConflict, errors.New("user role already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	ur := &UserRole{
		EntityID: entityID,
		UserID:   req.UserID,
		RoleID:   req.RoleID,
	}

	if err := s.repo.Create(ctx, ur); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(ur)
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
	ur, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("user role not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(ur)
	return &resp, http.StatusOK, nil
}

func (s *Service) Update(ctx context.Context, entityID, id uuid.UUID, req UpdateRequest) (*Response, int, error) {
	ur, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("user role not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	newUserID := ur.UserID
	if req.UserID != nil {
		if _, err := s.userRepo.FindByEntityAndID(ctx, entityID, *req.UserID); errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("user not found in this entity")
		} else if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		newUserID = *req.UserID
	}

	newRoleID := ur.RoleID
	if req.RoleID != nil {
		if _, err := s.roleRepo.FindByEntityAndID(ctx, entityID, *req.RoleID); errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("role not found in this entity")
		} else if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		newRoleID = *req.RoleID
	}

	if newUserID != ur.UserID || newRoleID != ur.RoleID {
		if _, err := s.repo.FindByEntityUserAndRole(ctx, entityID, newUserID, newRoleID); err == nil {
			return nil, http.StatusConflict, errors.New("user role already exists in this entity")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusInternalServerError, err
		}
	}

	ur.UserID = newUserID
	ur.RoleID = newRoleID

	if err := s.repo.Update(ctx, ur); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(ur)
	return &resp, http.StatusOK, nil
}

func (s *Service) Delete(ctx context.Context, entityID, id uuid.UUID) (int, error) {
	err := s.repo.DeleteByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, errors.New("user role not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
