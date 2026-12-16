package repository

import "context"

// RepoSet mengumpulkan instance repository yang terikat dalam satu transaksi database.
type RepoSet struct {
	Accounts       IAccountRepository
	Sessions       ISessionRepository
	LearningSpaces ILearningSpaceRepository
	JoinCodes      ISpaceJoinCodeRepository
	Enrollments    IEnrollmentRepository
	Subjects       ISubjectRepository
	Topics         ITopicRepository
	Materials      IMaterialRepository
	Progress       IMaterialProgressRepository
	Quizzes        IQuizRepository
	QuizVersions   IQuizVersionRepository
	QuizQuestions  IQuizQuestionRepository
	QuizOptions    IQuizOptionRepository
	QuizAttempts   IQuizAttemptRepository
}

// TxManager menjalankan operasi lintas repository secara atomik dalam satu transaksi.
type TxManager interface {
	WithinTx(ctx context.Context, fn func(RepoSet) error) error
}

// Pinger memeriksa kesiapan koneksi database untuk endpoint readiness.
type Pinger interface {
	Ping(ctx context.Context) error
}
