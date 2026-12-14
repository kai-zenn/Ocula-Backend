package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

type enrollmentRepo struct {
	db *gorm.DB
}

func NewEnrollmentRepository(db *gorm.DB) repository.IEnrollmentRepository {
	return &enrollmentRepo{db: db}
}

func (r *enrollmentRepo) Create(ctx context.Context, enrollment *entity.Enrollment) error {
	return mapErr(r.db.WithContext(ctx).Create(enrollment).Error)
}

func (r *enrollmentRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Enrollment, error) {
	var enrollment entity.Enrollment
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&enrollment).Error; err != nil {
		return nil, mapErr(err)
	}
	return &enrollment, nil
}

func (r *enrollmentRepo) FindActiveByStudentAndSpace(ctx context.Context, studentID, spaceID uuid.UUID) (*entity.Enrollment, error) {
	var enrollment entity.Enrollment
	if err := r.db.WithContext(ctx).
		Where("student_account_id = ? AND learning_space_id = ? AND status = ?", studentID, spaceID, "ACTIVE").
		Take(&enrollment).Error; err != nil {
		return nil, mapErr(err)
	}
	return &enrollment, nil
}

func (r *enrollmentRepo) ListByStudentID(ctx context.Context, studentID uuid.UUID) ([]entity.Enrollment, error) {
	enrollments := make([]entity.Enrollment, 0)
	if err := r.db.WithContext(ctx).
		Where("student_account_id = ?", studentID).
		Order("joined_at DESC").
		Find(&enrollments).Error; err != nil {
		return nil, err
	}
	return enrollments, nil
}

func (r *enrollmentRepo) ListByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) ([]entity.Enrollment, error) {
	enrollments := make([]entity.Enrollment, 0)
	if err := r.db.WithContext(ctx).
		Where("learning_space_id = ?", spaceID).
		Order("joined_at DESC").
		Find(&enrollments).Error; err != nil {
		return nil, err
	}
	return enrollments, nil
}

func (r *enrollmentRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string, endedAt time.Time) error {
	res := r.db.WithContext(ctx).
		Model(&entity.Enrollment{}).
		Where("id = ? AND status = ?", id, "ACTIVE").
		Updates(map[string]any{
			"status":   status,
			"ended_at": endedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrConflict
	}
	return nil
}

var _ repository.IEnrollmentRepository = (*enrollmentRepo)(nil)
