package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/entity"
)

var ErrNotFound = errors.New("repository: record not found")

type IAccountRepository interface {
	Create(ctx context.Context, account *entity.Account) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Account, error)
	FindByEmail(ctx context.Context, email string) (*entity.Account, error)
	FindByStudentCode(ctx context.Context, code string) (*entity.Account, error)
}

type ISessionRepository interface {
	Create(ctx context.Context, s *entity.AuthSession) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.AuthSession, error)
	FindByTokenHashForUpdate(ctx context.Context, tokenHash string) (*entity.AuthSession, error)
	MarkRotated(ctx context.Context, id, replacedBy uuid.UUID, at time.Time) error
	RevokeFamily(ctx context.Context, familyID uuid.UUID, at time.Time) (int64, error)
}

type RepoSet struct {
	Accounts IAccountRepository
	Sessions ISessionRepository
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(RepoSet) error) error
}

type Pinger interface {
	Ping(ctx context.Context) error
}
