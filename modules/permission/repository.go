package permission

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository bertugas melakukan operasi database (CRUD) untuk tabel permissions.
type Repository struct {
	db *gorm.DB
}

// NewRepository membuat instance Repository baru dengan koneksi GORM.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan data permission baru ke database.
func (r *Repository) Create(ctx context.Context, p *Permission) error {
	result := r.db.WithContext(ctx).Create(p)
	return result.Error
}

// FindAllByEntity mengambil semua permission milik entity tertentu, diurutkan dari yang terbaru.
func (r *Repository) FindAllByEntity(ctx context.Context, entityID uuid.UUID) ([]Permission, error) {
	var permissions []Permission

	result := r.db.WithContext(ctx).
		Where("entity_id = ?", entityID).
		Order("created_at DESC").
		Find(&permissions)

	if result.Error != nil {
		return nil, result.Error
	}

	return permissions, nil
}

// FindByEntityAndID mencari satu permission berdasarkan entity_id dan id.
func (r *Repository) FindByEntityAndID(ctx context.Context, entityID, id uuid.UUID) (*Permission, error) {
	var p Permission

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		First(&p)

	if result.Error != nil {
		return nil, result.Error
	}

	return &p, nil
}

// FindByEntityAndPermission mencari satu permission berdasarkan entity_id dan nama permission.
func (r *Repository) FindByEntityAndPermission(ctx context.Context, entityID uuid.UUID, permName string) (*Permission, error) {
	var p Permission

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND permission = ?", entityID, permName).
		First(&p)

	if result.Error != nil {
		return nil, result.Error
	}

	return &p, nil
}

// FindByEntityAndSlug mencari satu permission berdasarkan entity_id dan slug.
func (r *Repository) FindByEntityAndSlug(ctx context.Context, entityID uuid.UUID, slug string) (*Permission, error) {
	var p Permission

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND slug = ?", entityID, slug).
		First(&p)

	if result.Error != nil {
		return nil, result.Error
	}

	return &p, nil
}

// Update menyimpan perubahan data permission ke database.
func (r *Repository) Update(ctx context.Context, p *Permission) error {
	result := r.db.WithContext(ctx).Save(p)
	return result.Error
}

// DeleteByEntityAndID melakukan soft delete pada permission berdasarkan entity_id dan id.
func (r *Repository) DeleteByEntityAndID(ctx context.Context, entityID, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		Delete(&Permission{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
