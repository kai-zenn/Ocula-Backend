package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/entity"
)

type IEnrollmentRepository interface {
	Create(ctx context.Context, enrollment *entity.Enrollment) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Enrollment, error)
	FindByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.Enrollment, error)
	FindActiveByStudentAndSpace(ctx context.Context, studentID, spaceID uuid.UUID) (*entity.Enrollment, error)
	FindLatestByStudentAndSpace(ctx context.Context, studentID, spaceID uuid.UUID) (*entity.Enrollment, error)
	ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entity.Enrollment, error)
	ListByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) ([]entity.Enrollment, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string, endedAt time.Time) error
}
