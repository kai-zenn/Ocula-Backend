package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

// learningSpaceRepo mengimplementasikan ILearningSpaceRepository menggunakan GORM dan PostgreSQL.
type learningSpaceRepo struct {
	db *gorm.DB
}

// NewLearningSpaceRepository membuat instance repository untuk tabel learning_spaces.
func NewLearningSpaceRepository(db *gorm.DB) repository.ILearningSpaceRepository {
	return &learningSpaceRepo{db: db}
}

// Create menyimpan ruang belajar baru ke database.
func (lr *learningSpaceRepo) Create(ctx context.Context, space *entity.LearningSpace) error {
	return lr.db.WithContext(ctx).Create(space).Error
}

// FindByID mengambil detail ruang belajar berdasarkan primary key UUID.
func (lr *learningSpaceRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.LearningSpace, error) {
	var learningSpace entity.LearningSpace
	if err := lr.db.WithContext(ctx).Where("id = ?", id).Take(&learningSpace).Error; err != nil {
		return nil, mapErr(err)
	}
	return &learningSpace, nil
}

// ListByTeacherID mengambil daftar ruang belajar aktif yang dimiliki oleh guru tertentu.
func (lr *learningSpaceRepo) ListByTeacherID(ctx context.Context, teacherId uuid.UUID) ([]entity.LearningSpace, error) {
	learningSpaces := make([]entity.LearningSpace, 0)

	if err := lr.db.WithContext(ctx).
		Where("teacher_account_id = ? AND status = ?", teacherId, "ACTIVE").
		Order("created_at DESC").
		Find(&learningSpaces).Error; err != nil {
		return nil, err
	}

	return learningSpaces, nil
}

// ListByStudentID mengambil daftar ruang belajar aktif yang diikuti oleh siswa melalui enrollment aktif.
func (lr *learningSpaceRepo) ListByStudentID(ctx context.Context, studentId uuid.UUID) ([]entity.LearningSpace, error) {
	learningSpaces := make([]entity.LearningSpace, 0)

	if err := lr.db.WithContext(ctx).
		Joins("INNER JOIN enrollments e ON e.learning_space_id = learning_spaces.id").
		Where("e.student_account_id = ? AND e.status = ? AND learning_spaces.status = ?", studentId, "ACTIVE", "ACTIVE").
		Order("e.joined_at DESC").
		Find(&learningSpaces).Error; err != nil {
		return nil, err
	}

	return learningSpaces, nil
}

// Update memperbarui nama, deskripsi, dan status ruang belajar.
func (lr *learningSpaceRepo) Update(ctx context.Context, space *entity.LearningSpace) error {
	res := lr.db.WithContext(ctx).Model(&entity.LearningSpace{}).Where("id = ?", space.ID).Updates(map[string]any{
		"name":        space.Name,
		"description": space.Description,
		"status":      space.Status,
		"updated_at":  space.UpdatedAt,
	})

	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// spaceJoinCodeRepo mengimplementasikan ISpaceJoinCodeRepository menggunakan GORM dan PostgreSQL.
type spaceJoinCodeRepo struct {
	db *gorm.DB
}

// NewSpaceJoinCodeRepository membuat instance repository untuk tabel space_join_codes.
func NewSpaceJoinCodeRepository(db *gorm.DB) repository.ISpaceJoinCodeRepository {
	return &spaceJoinCodeRepo{db: db}
}

// Create menyimpan hash kode undangan ruang belajar baru ke database.
func (sjr *spaceJoinCodeRepo) Create(ctx context.Context, joinCode *entity.SpaceJoinCode) error {
	return sjr.db.WithContext(ctx).Create(joinCode).Error
}

// FindByID mengambil data kode undangan berdasarkan primary key UUID.
func (sjr *spaceJoinCodeRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.SpaceJoinCode, error) {
	var joinCode entity.SpaceJoinCode
	if err := sjr.db.WithContext(ctx).Where("id = ?", id).Take(&joinCode).Error; err != nil {
		return nil, mapErr(err)
	}
	return &joinCode, nil
}

// FindByCodeHashForUpdate mengambil data kode undangan berdasarkan hash dengan kunci baris FOR UPDATE.
func (sjr *spaceJoinCodeRepo) FindByCodeHashForUpdate(ctx context.Context, codeHash string) (*entity.SpaceJoinCode, error) {
	var code entity.SpaceJoinCode
	if err := sjr.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("code_hash = ?", codeHash).
		Take(&code).Error; err != nil {
		return nil, mapErr(err)
	}
	return &code, nil
}

// ListByLearningSpaceID mengambil seluruh kode undangan milik ruang belajar tertentu.
func (sjr *spaceJoinCodeRepo) ListByLearningSpaceID(ctx context.Context, spaceId uuid.UUID) ([]entity.SpaceJoinCode, error) {
	codes := make([]entity.SpaceJoinCode, 0)
	if err := sjr.db.WithContext(ctx).Where("learning_space_id = ?", spaceId).Order("created_at DESC").Find(&codes).Error; err != nil {
		return nil, err
	}
	return codes, nil
}

// IncrementUsage menambah jumlah pemakaian kode undangan secara atomik.
func (sjr *spaceJoinCodeRepo) IncrementUsage(ctx context.Context, id uuid.UUID) error {
	res := sjr.db.WithContext(ctx).
		Model(&entity.SpaceJoinCode{}).
		Where("id = ?", id).
		UpdateColumn("usage_count", gorm.Expr("usage_count + 1"))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return fmt.Errorf("repository: join code %s not found when incrementing usage", id)
	}
	return nil
}

// Revoke mencabut kode undangan yang masih aktif dengan mengisi waktu pencabutan.
func (sjr *spaceJoinCodeRepo) Revoke(ctx context.Context, id uuid.UUID, revokedAt time.Time) error {
	res := sjr.db.WithContext(ctx).
		Model(&entity.SpaceJoinCode{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", revokedAt)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

var (
	_ repository.ILearningSpaceRepository = (*learningSpaceRepo)(nil)
	_ repository.ISpaceJoinCodeRepository = (*spaceJoinCodeRepo)(nil)
)
