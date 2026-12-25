package role

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository bertugas melakukan operasi database (CRUD) untuk tabel roles.
type Repository struct {
	db *gorm.DB
}

// NewRepository membuat instance Repository baru dengan koneksi GORM.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan data role baru ke database.
func (r *Repository) Create(ctx context.Context, role *Role) error {
	result := r.db.WithContext(ctx).Create(role)
	return result.Error
}

// FindAllByEntity mengambil semua role milik entity tertentu, diurutkan dari yang terbaru.
func (r *Repository) FindAllByEntity(ctx context.Context, entityID uuid.UUID) ([]Role, error) {
	var roles []Role

	result := r.db.WithContext(ctx).
		Where("entity_id = ?", entityID).
		Order("created_at DESC").
		Find(&roles)

	if result.Error != nil {
		return nil, result.Error
	}

	return roles, nil
}

// FindByEntityAndID mencari satu role berdasarkan entity_id dan id.
func (r *Repository) FindByEntityAndID(ctx context.Context, entityID, id uuid.UUID) (*Role, error) {
	var role Role

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		First(&role)

	if result.Error != nil {
		return nil, result.Error
	}

	return &role, nil
}

// FindByEntityAndRole mencari satu role berdasarkan entity_id dan nama role.
func (r *Repository) FindByEntityAndRole(ctx context.Context, entityID uuid.UUID, roleName string) (*Role, error) {
	var role Role

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND role = ?", entityID, roleName).
		First(&role)

	if result.Error != nil {
		return nil, result.Error
	}

	return &role, nil
}

// FindByEntityAndSlug mencari satu role berdasarkan entity_id dan slug.
func (r *Repository) FindByEntityAndSlug(ctx context.Context, entityID uuid.UUID, slug string) (*Role, error) {
	var role Role

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND slug = ?", entityID, slug).
		First(&role)

	if result.Error != nil {
		return nil, result.Error
	}

	return &role, nil
}

// Update menyimpan perubahan data role ke database.
func (r *Repository) Update(ctx context.Context, role *Role) error {
	result := r.db.WithContext(ctx).Save(role)
	return result.Error
}

// DeleteByEntityAndID melakukan soft delete pada role berdasarkan entity_id dan id.
func (r *Repository) DeleteByEntityAndID(ctx context.Context, entityID, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		Delete(&Role{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
