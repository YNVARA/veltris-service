package userpermissionadditional

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository bertugas melakukan operasi database (CRUD) untuk tabel user_permission_additional.
type Repository struct {
	db *gorm.DB
}

// NewRepository membuat instance Repository baru dengan koneksi GORM.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan relasi user dan permission tambahan baru ke database.
func (r *Repository) Create(ctx context.Context, upa *UserPermissionAdditional) error {
	result := r.db.WithContext(ctx).Create(upa)
	return result.Error
}

// FindAllByEntity mengambil semua user_permission_additional milik entity tertentu.
// Jika userID diisi (bukan nil), hasil akan difilter berdasarkan user_id tersebut.
func (r *Repository) FindAllByEntity(ctx context.Context, entityID uuid.UUID, userID *uuid.UUID) ([]UserPermissionAdditional, error) {
	var list []UserPermissionAdditional

	query := r.db.WithContext(ctx).Where("entity_id = ?", entityID)
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	result := query.Order("created_at DESC").Find(&list)
	if result.Error != nil {
		return nil, result.Error
	}

	return list, nil
}

// FindByEntityAndID mencari satu user_permission_additional berdasarkan entity_id dan id.
func (r *Repository) FindByEntityAndID(ctx context.Context, entityID, id uuid.UUID) (*UserPermissionAdditional, error) {
	var upa UserPermissionAdditional

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		First(&upa)

	if result.Error != nil {
		return nil, result.Error
	}

	return &upa, nil
}

// FindByEntityUserAndPermission mencari data berdasarkan entity_id, user_id, dan permission_id.
func (r *Repository) FindByEntityUserAndPermission(ctx context.Context, entityID, userID, permissionID uuid.UUID) (*UserPermissionAdditional, error) {
	var upa UserPermissionAdditional

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND user_id = ? AND permission_id = ?", entityID, userID, permissionID).
		First(&upa)

	if result.Error != nil {
		return nil, result.Error
	}

	return &upa, nil
}

// Update menyimpan perubahan data user_permission_additional ke database.
func (r *Repository) Update(ctx context.Context, upa *UserPermissionAdditional) error {
	result := r.db.WithContext(ctx).Save(upa)
	return result.Error
}

// DeleteByEntityAndID melakukan soft delete pada user_permission_additional berdasarkan entity_id dan id.
func (r *Repository) DeleteByEntityAndID(ctx context.Context, entityID, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		Delete(&UserPermissionAdditional{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
