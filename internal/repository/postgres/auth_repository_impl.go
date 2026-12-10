package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

type accountRepo struct{ 
  db *gorm.DB 
}

func NewAccountRepository(db *gorm.DB) repository.IAccountRepository {
	return &accountRepo{db: db}
}

func (r *accountRepo) Create(ctx context.Context, account *entity.Account) error {
	return r.db.WithContext(ctx).Create(account).Error
}

func (r *accountRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Account, error) {
	var account entity.Account
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&account).Error; err != nil {
		return nil, mapErr(err)
	}
	return &account, nil
}

func (r *accountRepo) FindByEmail(ctx context.Context, email string) (*entity.Account, error) {
	var account entity.Account
	if err := r.db.WithContext(ctx).
		Where("email IS NOT NULL AND lower(email) = ?", strings.ToLower(email)).
		Take(&account).Error; err != nil {
		return nil, mapErr(err)
	}
	return &account, nil
}

func (r *accountRepo) FindByStudentCode(ctx context.Context, code string) (*entity.Account, error) {
	var account entity.Account
	if err := r.db.WithContext(ctx).
		Where("role = ? AND student_code = ?", entity.RoleStudent, strings.ToUpper(code)).
		Take(&account).Error; err != nil {
		return nil, mapErr(err)
	}
	return &account, nil
}

type sessionRepo struct{ db *gorm.DB }

func NewSessionRepository(db *gorm.DB) repository.ISessionRepository {
	return &sessionRepo{db: db}
}

func (r *sessionRepo) Create(ctx context.Context, s *entity.AuthSession) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *sessionRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.AuthSession, error) {
	var s entity.AuthSession
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&s).Error; err != nil {
		return nil, mapErr(err)
	}
	return &s, nil
}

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

func (r *sessionRepo) RevokeFamily(ctx context.Context, familyID uuid.UUID, at time.Time) (int64, error) {
	res := r.db.WithContext(ctx).
		Model(&entity.AuthSession{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Update("revoked_at", at)
	return res.RowsAffected, res.Error
}

type gormTxManager struct{ db *gorm.DB }

func NewPinger(db *gorm.DB) repository.Pinger       { return &gormTxManager{db: db} }
func NewTxManager(db *gorm.DB) repository.TxManager { return &gormTxManager{db: db} }

func (s *gormTxManager) WithinTx(ctx context.Context, fn func(repository.RepoSet) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(repository.RepoSet{
			Accounts: NewAccountRepository(tx),
			Sessions: NewSessionRepository(tx),
		})
	})
}

func (s *gormTxManager) Ping(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

func mapErr(err error) error {
  if errors.Is(err, gorm.ErrRecordNotFound) {
		return repository.ErrNotFound
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return repository.ErrConflict
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return repository.ErrConflict
	}
	return err
}

var (
	_ repository.IAccountRepository = (*accountRepo)(nil)
	_ repository.ISessionRepository = (*sessionRepo)(nil)
	_ repository.TxManager          = (*gormTxManager)(nil)
)
