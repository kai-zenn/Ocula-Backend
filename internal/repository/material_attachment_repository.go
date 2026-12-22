package repository

import (
	"context"

	"github.com/google/uuid"

	"ocula-backend/internal/entity"
)

// IMaterialAttachmentRepository mendefinisikan akses data untuk lampiran materi.
type IMaterialAttachmentRepository interface {
	Create(ctx context.Context, attachment *entity.MaterialAttachment) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.MaterialAttachment, error)
	ListByMaterialID(ctx context.Context, materialID uuid.UUID) ([]entity.MaterialAttachment, error)
	CountByMaterialID(ctx context.Context, materialID uuid.UUID) (int64, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
