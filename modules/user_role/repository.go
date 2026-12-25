package userrole

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository bertugas melakukan operasi database (CRUD) untuk tabel user_roles.
type Repository struct {
	db *gorm.DB
}

// NewRepository membuat instance Repository baru dengan koneksi GORM.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan relasi user dan role baru ke database.
func (r *Repository) Create(ctx context.Context, ur *UserRole) error {
	result := r.db.WithContext(ctx).Create(ur)
	return result.Error
}

// FindAllByEntity mengambil semua user_roles milik entity tertentu.
// Jika userID diisi (bukan nil), hasil akan difilter berdasarkan user_id tersebut.
func (r *Repository) FindAllByEntity(ctx context.Context, entityID uuid.UUID, userID *uuid.UUID) ([]UserRole, error) {
	var list []UserRole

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

// FindByEntityAndID mencari satu user_role berdasarkan entity_id dan id.
func (r *Repository) FindByEntityAndID(ctx context.Context, entityID, id uuid.UUID) (*UserRole, error) {
	var ur UserRole

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		First(&ur)

	if result.Error != nil {
		return nil, result.Error
	}

	return &ur, nil
}

// FindByEntityUserAndRole mencari user_role berdasarkan entity_id, user_id, dan role_id.
func (r *Repository) FindByEntityUserAndRole(ctx context.Context, entityID, userID, roleID uuid.UUID) (*UserRole, error) {
	var ur UserRole

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND user_id = ? AND role_id = ?", entityID, userID, roleID).
		First(&ur)

	if result.Error != nil {
		return nil, result.Error
	}

	return &ur, nil
}

// Update menyimpan perubahan data user_role ke database.
func (r *Repository) Update(ctx context.Context, ur *UserRole) error {
	result := r.db.WithContext(ctx).Save(ur)
	return result.Error
}

// DeleteByEntityAndID melakukan soft delete pada user_role berdasarkan entity_id dan id.
func (r *Repository) DeleteByEntityAndID(ctx context.Context, entityID, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		Delete(&UserRole{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
