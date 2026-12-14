package postgres

import (
	"context"
	"errors"
	"ocula-backend/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type gormTxManager struct{ db *gorm.DB }

func NewPinger(db *gorm.DB) repository.Pinger       { return &gormTxManager{db: db} }
func NewTxManager(db *gorm.DB) repository.TxManager { return &gormTxManager{db: db} }

func (s *gormTxManager) WithinTx(ctx context.Context, fn func(repository.RepoSet) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(repository.RepoSet{
			Accounts:       NewAccountRepository(tx),
			Sessions:       NewSessionRepository(tx),
			LearningSpaces: NewLearningSpaceRepository(tx),
			JoinCodes:      NewSpaceJoinCodeRepository(tx),
			Enrollments:    NewEnrollmentRepository(tx),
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
