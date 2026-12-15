package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

// accountRepo mengimplementasikan IAccountRepository menggunakan GORM dan PostgreSQL.
type accountRepo struct {
	db *gorm.DB
}

// NewAccountRepository membuat instance repository untuk tabel accounts.
func NewAccountRepository(db *gorm.DB) repository.IAccountRepository {
	return &accountRepo{db: db}
}

// Create menyimpan record akun guru atau siswa baru ke database.
func (r *accountRepo) Create(ctx context.Context, account *entity.Account) error {
	return r.db.WithContext(ctx).Create(account).Error
}

// FindByID mencari akun berdasarkan primary key UUID.
func (r *accountRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Account, error) {
	var account entity.Account
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&account).Error; err != nil {
		return nil, mapErr(err)
	}
	return &account, nil
}

// FindByEmail mencari akun berdasarkan alamat email secara case-insensitive.
func (r *accountRepo) FindByEmail(ctx context.Context, email string) (*entity.Account, error) {
	var account entity.Account
	if err := r.db.WithContext(ctx).
		Where("email IS NOT NULL AND lower(email) = ?", strings.ToLower(email)).
		Take(&account).Error; err != nil {
		return nil, mapErr(err)
	}
	return &account, nil
}

// FindByStudentCode mencari akun siswa berdasarkan kode siswa unik.
func (r *accountRepo) FindByStudentCode(ctx context.Context, code string) (*entity.Account, error) {
	var account entity.Account
	if err := r.db.WithContext(ctx).
		Where("role = ? AND student_code = ?", entity.RoleStudent, strings.ToUpper(code)).
		Take(&account).Error; err != nil {
		return nil, mapErr(err)
	}
	return &account, nil
}

// sessionRepo mengimplementasikan ISessionRepository menggunakan GORM dan PostgreSQL.
type sessionRepo struct {
	db *gorm.DB
}

// NewSessionRepository membuat instance repository untuk tabel auth_sessions.
func NewSessionRepository(db *gorm.DB) repository.ISessionRepository {
	return &sessionRepo{db: db}
}

// Create menyimpan sesi autentikasi dan hash refresh token baru ke database.
func (r *sessionRepo) Create(ctx context.Context, s *entity.AuthSession) error {
	return r.db.WithContext(ctx).Create(s).Error
}

// FindByID mengambil sesi autentikasi berdasarkan ID sesi.
func (r *sessionRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.AuthSession, error) {
	var s entity.AuthSession
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&s).Error; err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

// FindByTokenHashForUpdate mengambil sesi berdasarkan hash refresh token dengan kunci baris FOR UPDATE.
func (r *sessionRepo) FindByTokenHashForUpdate(ctx context.Context, tokenHash string) (*entity.AuthSession, error) {
	var s entity.AuthSession
	if err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("refresh_token_hash = ?", tokenHash).
		Take(&s).Error; err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

// MarkRotated menandai sesi lama telah dicabut dan digantikan oleh sesi baru saat rotasi token.
func (r *sessionRepo) MarkRotated(ctx context.Context, id, replacedBy uuid.UUID, at time.Time) error {
	res := r.db.WithContext(ctx).
		Model(&entity.AuthSession{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Updates(map[string]any{
			"revoked_at":             at,
			"last_used_at":           at,
			"replaced_by_session_id": replacedBy,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected != 1 {
		return fmt.Errorf("repository: session %s was not active when rotating", id)
	}
	return nil
}

// RevokeFamily mencabut seluruh sesi aktif yang tergabung dalam satu family_id.
func (r *sessionRepo) RevokeFamily(ctx context.Context, familyID uuid.UUID, at time.Time) (int64, error) {
	res := r.db.WithContext(ctx).
		Model(&entity.AuthSession{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Update("revoked_at", at)
	return res.RowsAffected, res.Error
}

var (
	_ repository.IAccountRepository = (*accountRepo)(nil)
	_ repository.ISessionRepository = (*sessionRepo)(nil)
)
