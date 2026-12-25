package rolepermission

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository bertugas melakukan operasi database (CRUD) untuk tabel role_permissions.
type Repository struct {
	db *gorm.DB
}

// NewRepository membuat instance Repository baru dengan koneksi GORM.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan relasi role dan permission baru ke database.
func (r *Repository) Create(ctx context.Context, rp *RolePermission) error {
	result := r.db.WithContext(ctx).Create(rp)
	return result.Error
}

// FindAllByEntity mengambil semua role_permissions milik entity tertentu.
// Jika roleID diisi (bukan nil), hasil akan difilter berdasarkan role_id tersebut.
func (r *Repository) FindAllByEntity(ctx context.Context, entityID uuid.UUID, roleID *uuid.UUID) ([]RolePermission, error) {
	var list []RolePermission

	query := r.db.WithContext(ctx).Where("entity_id = ?", entityID)
	if roleID != nil {
		query = query.Where("role_id = ?", *roleID)
	}

	result := query.Order("created_at DESC").Find(&list)
	if result.Error != nil {
		return nil, result.Error
	}

	return list, nil
}

// FindByEntityAndID mencari satu role_permission berdasarkan entity_id dan id.
func (r *Repository) FindByEntityAndID(ctx context.Context, entityID, id uuid.UUID) (*RolePermission, error) {
	var rp RolePermission

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		First(&rp)

	if result.Error != nil {
		return nil, result.Error
	}

	return &rp, nil
}

// FindByEntityRoleAndPermission mencari role_permission berdasarkan entity_id, role_id, dan permission_id.
func (r *Repository) FindByEntityRoleAndPermission(ctx context.Context, entityID, roleID, permissionID uuid.UUID) (*RolePermission, error) {
	var rp RolePermission

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND role_id = ? AND permission_id = ?", entityID, roleID, permissionID).
		First(&rp)

	if result.Error != nil {
		return nil, result.Error
	}

	return &rp, nil
}

// Update menyimpan perubahan data role_permission ke database.
func (r *Repository) Update(ctx context.Context, rp *RolePermission) error {
	result := r.db.WithContext(ctx).Save(rp)
	return result.Error
}

// DeleteByEntityAndID melakukan soft delete pada role_permission berdasarkan entity_id dan id.
func (r *Repository) DeleteByEntityAndID(ctx context.Context, entityID, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		Delete(&RolePermission{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
