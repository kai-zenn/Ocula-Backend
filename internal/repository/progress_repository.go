package repository

import (
	"context"

	"github.com/google/uuid"

	"ocula-backend/internal/entity"
)

type IMaterialProgressRepository interface {
	FindByEnrollmentAndMaterial(ctx context.Context, enrollmentID uuid.UUID, materialID uuid.UUID) (*entity.MaterialProgress, error)
	Upsert(ctx context.Context, progress *entity.MaterialProgress) error
	ListByEnrollmentID(ctx context.Context, enrollmentID uuid.UUID) ([]entity.MaterialProgress, error)
	CountCompletedByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) (int64, error)
}
