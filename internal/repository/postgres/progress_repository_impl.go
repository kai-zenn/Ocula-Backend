package postgres

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

// materialProgressRepo mengimplementasikan IMaterialProgressRepository menggunakan GORM dan PostgreSQL.
type materialProgressRepo struct {
	db *gorm.DB
}

// NewMaterialProgressRepository membuat instance repository untuk tabel material_progress.
func NewMaterialProgressRepository(db *gorm.DB) repository.IMaterialProgressRepository {
	return &materialProgressRepo{db: db}
}

// FindByEnrollmentAndMaterial mengambil catatan progres belajar siswa pada materi tertentu.
func (r *materialProgressRepo) FindByEnrollmentAndMaterial(
	ctx context.Context,
	enrollmentID uuid.UUID,
	materialID uuid.UUID,
) (*entity.MaterialProgress, error) {
	var progress entity.MaterialProgress
	if err := r.db.WithContext(ctx).
		Where("enrollment_id = ? AND material_id = ?", enrollmentID, materialID).
		Take(&progress).Error; err != nil {
		return nil, mapErr(err)
	}
	return &progress, nil
}

// Upsert menyimpan atau memperbarui progres belajar siswa secara idempoten berdasarkan enrollment dan materi.
func (r *materialProgressRepo) Upsert(ctx context.Context, progress *entity.MaterialProgress) error {
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "enrollment_id"},
				{Name: "material_id"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"status",
				"first_opened_at",
				"last_accessed_at",
				"completed_at",
				"updated_at",
			}),
		}).
		Create(progress).Error
}

// ListByEnrollmentID mengambil seluruh riwayat progres materi milik satu enrollment.
func (r *materialProgressRepo) ListByEnrollmentID(ctx context.Context, enrollmentID uuid.UUID) ([]entity.MaterialProgress, error) {
	list := make([]entity.MaterialProgress, 0)
	if err := r.db.WithContext(ctx).
		Where("enrollment_id = ?", enrollmentID).
		Order("updated_at DESC, created_at DESC").
		Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// CountCompletedByLearningSpaceID menghitung total materi berstatus COMPLETED di dalam satu ruang belajar.
func (r *materialProgressRepo) CountCompletedByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&entity.MaterialProgress{}).
		Joins("INNER JOIN materials m ON m.id = material_progress.material_id").
		Joins("INNER JOIN topics t ON t.id = m.topic_id").
		Joins("INNER JOIN subjects s ON s.id = t.subject_id").
		Where("s.learning_space_id = ? AND material_progress.status = ?", spaceID, "COMPLETED").
		Count(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

var _ repository.IMaterialProgressRepository = (*materialProgressRepo)(nil)
