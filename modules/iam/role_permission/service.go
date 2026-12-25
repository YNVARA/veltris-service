package rolepermission

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/modules/iam/permission"
	"github.com/ynvara/veltris-service/modules/iam/role"
)

// Service contains business logic for managing role_permissions within an entity.
type Service struct {
	repo     *Repository
	roleRepo *role.Repository
	permRepo *permission.Repository
}

// NewService creates a new role_permission Service.
func NewService(repo *Repository, roleRepo *role.Repository, permRepo *permission.Repository) *Service {
	return &Service{
		repo:     repo,
		roleRepo: roleRepo,
		permRepo: permRepo,
	}
}

func (s *Service) Create(ctx context.Context, entityID uuid.UUID, req CreateRequest) (*Response, int, error) {
	if _, err := s.roleRepo.FindByEntityAndID(ctx, entityID, req.RoleID); errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("role not found in this entity")
	} else if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if _, err := s.permRepo.FindByEntityAndID(ctx, entityID, req.PermissionID); errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("permission not found in this entity")
	} else if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if _, err := s.repo.FindByEntityRoleAndPermission(ctx, entityID, req.RoleID, req.PermissionID); err == nil {
		return nil, http.StatusConflict, errors.New("role permission already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	rp := &RolePermission{
		EntityID:     entityID,
		RoleID:       req.RoleID,
		PermissionID: req.PermissionID,
		Create:       req.Create,
		Read:         req.Read,
		Update:       req.Update,
		Delete:       req.Delete,
	}

	if err := s.repo.Create(ctx, rp); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(rp)
	return &resp, http.StatusCreated, nil
}

func (s *Service) List(ctx context.Context, entityID uuid.UUID, roleID *uuid.UUID) ([]Response, int, error) {
	list, err := s.repo.FindAllByEntity(ctx, entityID, roleID)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return toResponseList(list), http.StatusOK, nil
}

func (s *Service) GetByID(ctx context.Context, entityID, id uuid.UUID) (*Response, int, error) {
	rp, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("role permission not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(rp)
	return &resp, http.StatusOK, nil
}

func (s *Service) Update(ctx context.Context, entityID, id uuid.UUID, req UpdateRequest) (*Response, int, error) {
	rp, err := s.repo.FindByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("role permission not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	newRoleID := rp.RoleID
	if req.RoleID != nil {
		if _, err := s.roleRepo.FindByEntityAndID(ctx, entityID, *req.RoleID); errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("role not found in this entity")
		} else if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		newRoleID = *req.RoleID
	}

	newPermID := rp.PermissionID
	if req.PermissionID != nil {
		if _, err := s.permRepo.FindByEntityAndID(ctx, entityID, *req.PermissionID); errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusNotFound, errors.New("permission not found in this entity")
		} else if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		newPermID = *req.PermissionID
	}

	if newRoleID != rp.RoleID || newPermID != rp.PermissionID {
		if _, err := s.repo.FindByEntityRoleAndPermission(ctx, entityID, newRoleID, newPermID); err == nil {
			return nil, http.StatusConflict, errors.New("role permission already exists in this entity")
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, http.StatusInternalServerError, err
		}
	}

	rp.RoleID = newRoleID
	rp.PermissionID = newPermID

	if req.Create != nil {
		rp.Create = *req.Create
	}
	if req.Read != nil {
		rp.Read = *req.Read
	}
	if req.Update != nil {
		rp.Update = *req.Update
	}
	if req.Delete != nil {
		rp.Delete = *req.Delete
	}

	if err := s.repo.Update(ctx, rp); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(rp)
	return &resp, http.StatusOK, nil
}

func (s *Service) Delete(ctx context.Context, entityID, id uuid.UUID) (int, error) {
	err := s.repo.DeleteByEntityAndID(ctx, entityID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, errors.New("role permission not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}
