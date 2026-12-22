package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

// materialAttachmentRepo mengimplementasikan IMaterialAttachmentRepository menggunakan GORM dan PostgreSQL.
type materialAttachmentRepo struct {
	db *gorm.DB
}

// NewMaterialAttachmentRepository membuat instance repository untuk tabel material_attachments.
func NewMaterialAttachmentRepository(db *gorm.DB) repository.IMaterialAttachmentRepository {
	return &materialAttachmentRepo{db: db}
}

// Create menyimpan metadata lampiran baru.
func (r *materialAttachmentRepo) Create(ctx context.Context, attachment *entity.MaterialAttachment) error {
	return mapErr(r.db.WithContext(ctx).Create(attachment).Error)
}

// FindByID mengambil lampiran berdasarkan primary key UUID.
func (r *materialAttachmentRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.MaterialAttachment, error) {
	var attachment entity.MaterialAttachment
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&attachment).Error; err != nil {
		return nil, mapErr(err)
	}
	return &attachment, nil
}

// ListByMaterialID mengambil seluruh lampiran materi, diurutkan dari yang paling lama.
func (r *materialAttachmentRepo) ListByMaterialID(ctx context.Context, materialID uuid.UUID) ([]entity.MaterialAttachment, error) {
	attachments := make([]entity.MaterialAttachment, 0)
	if err := r.db.WithContext(ctx).
		Where("material_id = ?", materialID).
		Order("created_at ASC").
		Find(&attachments).Error; err != nil {
		return nil, err
	}
	return attachments, nil
}

// CountByMaterialID menghitung jumlah lampiran pada sebuah materi.
func (r *materialAttachmentRepo) CountByMaterialID(ctx context.Context, materialID uuid.UUID) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).
		Model(&entity.MaterialAttachment{}).
		Where("material_id = ?", materialID).
		Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

// Delete menghapus metadata lampiran. Mengembalikan repository.ErrNotFound jika tidak ada baris yang terhapus.
func (r *materialAttachmentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.MaterialAttachment{})
	if res.Error != nil {
		return mapErr(res.Error)
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

var _ repository.IMaterialAttachmentRepository = (*materialAttachmentRepo)(nil)
