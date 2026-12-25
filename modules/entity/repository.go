package entity

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository bertugas melakukan operasi database (CRUD) untuk tabel entities.
type Repository struct {
	db *gorm.DB
}

// NewRepository membuat instance Repository baru dengan koneksi GORM.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan data entity baru ke database.
func (r *Repository) Create(ctx context.Context, ent *Entity) error {
	result := r.db.WithContext(ctx).Create(ent)
	return result.Error
}

// FindAll mengambil semua data entity, diurutkan dari yang terbaru.
func (r *Repository) FindAll(ctx context.Context) ([]Entity, error) {
	var entities []Entity

	result := r.db.WithContext(ctx).
		Order("created_at DESC").
		Find(&entities)

	if result.Error != nil {
		return nil, result.Error
	}

	return entities, nil
}

// FindByID mencari satu entity berdasarkan ID (UUID).
func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*Entity, error) {
	return r.findOne(ctx, "id = ?", id)
}

// FindByKey mencari satu entity berdasarkan key.
func (r *Repository) FindByKey(ctx context.Context, key string) (*Entity, error) {
	return r.findOne(ctx, "key = ?", key)
}

// FindBySlug mencari satu entity berdasarkan slug.
func (r *Repository) FindBySlug(ctx context.Context, slug string) (*Entity, error) {
	return r.findOne(ctx, "slug = ?", slug)
}

// Update menyimpan perubahan data entity ke database.
func (r *Repository) Update(ctx context.Context, ent *Entity) error {
	result := r.db.WithContext(ctx).Save(ent)
	return result.Error
}

// Delete melakukan soft delete pada entity berdasarkan ID.
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Entity{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// findOne adalah helper untuk mengambil satu data entity berdasarkan kondisi WHERE.
func (r *Repository) findOne(ctx context.Context, condition string, value any) (*Entity, error) {
	var ent Entity

	result := r.db.WithContext(ctx).
		Where(condition, value).
		First(&ent)

	if result.Error != nil {
		return nil, result.Error
	}

	return &ent, nil
}
