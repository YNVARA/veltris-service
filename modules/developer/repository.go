package developer

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repository bertugas melakukan operasi database (CRUD) untuk tabel developers.
type Repository struct {
	db *gorm.DB
}

// NewRepository membuat instance Repository baru dengan koneksi GORM.
func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

// Create menyimpan data developer baru ke database.
func (r *Repository) Create(ctx context.Context, dev *Developer) error {
	result := r.db.WithContext(ctx).Create(dev)
	return result.Error
}

// FindAll mengambil semua data developer, diurutkan dari yang terbaru.
func (r *Repository) FindAll(ctx context.Context) ([]Developer, error) {
	var developers []Developer

	result := r.db.WithContext(ctx).
		Order("created_at DESC").
		Find(&developers)

	if result.Error != nil {
		return nil, result.Error
	}

	return developers, nil
}

// FindByID mencari satu developer berdasarkan ID (UUID).
func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*Developer, error) {
	return r.findOne(ctx, "id = ?", id)
}

// FindByEmail mencari satu developer berdasarkan alamat email.
func (r *Repository) FindByEmail(ctx context.Context, email string) (*Developer, error) {
	return r.findOne(ctx, "email = ?", email)
}

// Update menyimpan perubahan data developer ke database.
func (r *Repository) Update(ctx context.Context, dev *Developer) error {
	result := r.db.WithContext(ctx).Save(dev)
	return result.Error
}

// Delete melakukan soft delete pada developer berdasarkan ID
// (mengisi kolom deleted_at, data tidak benar-benar dihapus permanen).
func (r *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&Developer{})

	if result.Error != nil {
		return result.Error
	}

	// Jika tidak ada baris yang terpengaruh, berarti data dengan ID tersebut tidak ada.
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// findOne adalah helper untuk mengambil satu data developer berdasarkan kondisi WHERE.
func (r *Repository) findOne(ctx context.Context, condition string, value any) (*Developer, error) {
	var dev Developer

	result := r.db.WithContext(ctx).
		Where(condition, value).
		First(&dev)

	if result.Error != nil {
		return nil, result.Error
	}

	return &dev, nil
}
