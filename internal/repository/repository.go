package repository

import "context"

type RepoSet struct {
	Accounts       IAccountRepository
	Sessions       ISessionRepository
	LearningSpaces ILearningSpaceRepository
	JoinCodes      ISpaceJoinCodeRepository
	Enrollments    IEnrollmentRepository
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(RepoSet) error) error
}

type Pinger interface {
	Ping(ctx context.Context) error
}
