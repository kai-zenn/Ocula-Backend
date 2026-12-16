package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"ocula-backend/internal/repository"
)

// gormTxManager mengelola transaksi database GORM serta pemeriksaan koneksi PostgreSQL.
type gormTxManager struct {
	db *gorm.DB
}

// NewPinger membuat instance Pinger untuk mengecek koneksi database.
func NewPinger(db *gorm.DB) repository.Pinger {
	return &gormTxManager{db: db}
}

// NewTxManager membuat instance TxManager berbasis transaksi GORM.
func NewTxManager(db *gorm.DB) repository.TxManager {
	return &gormTxManager{db: db}
}

// WithinTx membuka transaksi database dan menyuntikkan RepoSet berbasis tx ke callback.
func (s *gormTxManager) WithinTx(ctx context.Context, fn func(repository.RepoSet) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(repository.RepoSet{
			Accounts:       NewAccountRepository(tx),
			Sessions:       NewSessionRepository(tx),
			LearningSpaces: NewLearningSpaceRepository(tx),
			JoinCodes:      NewSpaceJoinCodeRepository(tx),
			Enrollments:    NewEnrollmentRepository(tx),
			Subjects:       NewSubjectRepository(tx),
			Topics:         NewTopicRepository(tx),
			Materials:      NewMaterialRepository(tx),
			Progress:       NewMaterialProgressRepository(tx),
			Quizzes:        NewQuizRepository(tx),
			QuizVersions:   NewQuizVersionRepository(tx),
			QuizQuestions:  NewQuizQuestionRepository(tx),
			QuizOptions:    NewQuizOptionRepository(tx),
			QuizAttempts:   NewQuizAttemptRepository(tx),
		})
	})
}

// Ping memverifikasi bahwa koneksi SQL ke PostgreSQL masih aktif.
func (s *gormTxManager) Ping(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// mapErr menerjemahkan error GORM dan PostgreSQL menjadi error standar domain repository.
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
	_ repository.TxManager = (*gormTxManager)(nil)
	_ repository.Pinger    = (*gormTxManager)(nil)
)
