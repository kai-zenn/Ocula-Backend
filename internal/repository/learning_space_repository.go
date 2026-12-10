package repository

import (
	"context"
	"ocula-backend/internal/entity"
	"time"

	"github.com/google/uuid"
)

type ILearningSpaceRepository interface {
	Create(ctx context.Context, space *entity.LearningSpace) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.LearningSpace, error)
	ListByTeacherID(ctx context.Context, teacherId uuid.UUID) ([]entity.LearningSpace, error)
	ListByStudentID(ctx context.Context, studentId uuid.UUID) ([]entity.LearningSpace, error)
	Update(ctx context.Context, space *entity.LearningSpace) error
}

type ISpaceJoinCodeRepository interface {
 	Create(ctx context.Context, joinCode *entity.SpaceJoinCode) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.SpaceJoinCode, error)
	FindByCodeHashForUpdate(ctx context.Context, codeHash string) (*entity.SpaceJoinCode, error)
	ListByLearningSpaceID(ctx context.Context, spaceId uuid.UUID) ([]entity.SpaceJoinCode, error)
	IncrementUsage(ctx context.Context, id uuid.UUID) error
	Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error
}
