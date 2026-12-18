package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

// enrollmentRepo mengimplementasikan IEnrollmentRepository menggunakan GORM dan PostgreSQL.
type enrollmentRepo struct {
	db *gorm.DB
}

// NewEnrollmentRepository membuat instance repository untuk tabel enrollments.
func NewEnrollmentRepository(db *gorm.DB) repository.IEnrollmentRepository {
	return &enrollmentRepo{db: db}
}

// Create menyimpan record keikutsertaan siswa baru ke ruang belajar.
func (r *enrollmentRepo) Create(ctx context.Context, enrollment *entity.Enrollment) error {
	return mapErr(r.db.WithContext(ctx).Create(enrollment).Error)
}

// FindByID mengambil data enrollment berdasarkan primary key UUID.
func (r *enrollmentRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Enrollment, error) {
	var enrollment entity.Enrollment
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&enrollment).Error; err != nil {
		return nil, mapErr(err)
	}
	return &enrollment, nil
}

func (r *enrollmentRepo) FindByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.Enrollment, error) {
	var enrollment entity.Enrollment
	if err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		Take(&enrollment).Error; err != nil {
		return nil, mapErr(err)
	}
	return &enrollment, nil
}

func (r *enrollmentRepo) FindLatestByStudentAndSpace(ctx context.Context, studentID, spaceID uuid.UUID) (*entity.Enrollment, error) {
	var e entity.Enrollment
	if err := r.db.WithContext(ctx).
		Where("student_account_id = ? AND learning_space_id = ?", studentID, spaceID).
		Order("created_at DESC, id DESC").
		First(&e).Error; err != nil {
		return nil, mapErr(err)
	}
	return &e, nil
}

// FindActiveByStudentAndSpace mencari enrollment aktif milik siswa pada ruang belajar tertentu.
func (r *enrollmentRepo) FindActiveByStudentAndSpace(ctx context.Context, studentID, spaceID uuid.UUID) (*entity.Enrollment, error) {
	var enrollment entity.Enrollment
	if err := r.db.WithContext(ctx).
		Where("student_account_id = ? AND learning_space_id = ? AND status = ?", studentID, spaceID, "ACTIVE").
		Take(&enrollment).Error; err != nil {
		return nil, mapErr(err)
	}
	return &enrollment, nil
}

// ListByStudentID mengambil seluruh riwayat enrollment milik siswa tertentu.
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

// ListByLearningSpaceID mengambil seluruh daftar enrollment pada ruang belajar tertentu.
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

// UpdateStatus mengubah status enrollment aktif menjadi LEFT atau REMOVED beserta waktu berakhirnya.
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
