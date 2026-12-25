package user

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository bertugas melakukan operasi database (CRUD) untuk tabel users.
type Repository struct {
	db *gorm.DB
}

// NewRepository membuat instance Repository baru dengan koneksi GORM.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan data user baru ke database.
func (r *Repository) Create(ctx context.Context, u *User) error {
	result := r.db.WithContext(ctx).Create(u)
	return result.Error
}

// FindByEntityAndValue mencari user berdasarkan entity_id dan value.
func (r *Repository) FindByEntityAndValue(ctx context.Context, entityID uuid.UUID, value string) (*User, error) {
	var u User

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND value = ?", entityID, value).
		First(&u)

	if result.Error != nil {
		return nil, result.Error
	}

	return &u, nil
}

// FindByEntityAndID mencari user berdasarkan entity_id dan user id.
func (r *Repository) FindByEntityAndID(ctx context.Context, entityID, id uuid.UUID) (*User, error) {
	var u User

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND id = ?", entityID, id).
		First(&u)

	if result.Error != nil {
		return nil, result.Error
	}

	return &u, nil
}

// FindByEntityAndSlug mencari user berdasarkan entity_id dan slug.
func (r *Repository) FindByEntityAndSlug(ctx context.Context, entityID uuid.UUID, slug string) (*User, error) {
	var u User

	result := r.db.WithContext(ctx).
		Where("entity_id = ? AND slug = ?", entityID, slug).
		First(&u)

	if result.Error != nil {
		return nil, result.Error
	}

	return &u, nil
}

// FindAllByEntity mengambil semua user milik entity tertentu, diurutkan dari yang terbaru.
func (r *Repository) FindAllByEntity(ctx context.Context, entityID uuid.UUID) ([]User, error) {
	var users []User

	result := r.db.WithContext(ctx).
		Where("entity_id = ?", entityID).
		Order("created_at DESC").
		Find(&users)

	if result.Error != nil {
		return nil, result.Error
	}

	return users, nil
}
