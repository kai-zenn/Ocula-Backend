package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/entity"
)

type IQuizRepository interface {
	Create(ctx context.Context, quiz *entity.Quiz) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Quiz, error)
	ListByTopicID(ctx context.Context, topicID uuid.UUID) ([]entity.Quiz, error)
	ListPublishedByTopicID(ctx context.Context, topicID uuid.UUID) ([]entity.Quiz, error)
	Update(ctx context.Context, quiz *entity.Quiz) error
}

type IQuizVersionRepository interface {
	Create(ctx context.Context, version *entity.QuizVersion) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.QuizVersion, error)
	FindLatestPublishedByQuizID(ctx context.Context, quizID uuid.UUID) (*entity.QuizVersion, error)
	FindDraftByQuizID(ctx context.Context, quizID uuid.UUID) (*entity.QuizVersion, error)
	ListByQuizID(ctx context.Context, quizID uuid.UUID) ([]entity.QuizVersion, error)
	NextVersionNumber(ctx context.Context, quizID uuid.UUID) (int, error)
	Update(ctx context.Context, version *entity.QuizVersion) error
	Publish(ctx context.Context, versionID uuid.UUID, publishedAt time.Time) error
}

type IQuizQuestionRepository interface {
	Create(ctx context.Context, question *entity.QuizQuestion) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.QuizQuestion, error)
	ListByVersionID(ctx context.Context, versionID uuid.UUID) ([]entity.QuizQuestion, error)
	Update(ctx context.Context, question *entity.QuizQuestion) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type IQuizOptionRepository interface {
	Create(ctx context.Context, option *entity.QuizOption) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.QuizOption, error)
	ListByQuestionID(ctx context.Context, questionID uuid.UUID) ([]entity.QuizOption, error)
	ListByQuestionIDs(ctx context.Context, questionIDs []uuid.UUID) ([]entity.QuizOption, error)
	Update(ctx context.Context, option *entity.QuizOption) error
	Delete(ctx context.Context, id uuid.UUID) error
	DeleteByQuestionID(ctx context.Context, questionID uuid.UUID) error
}

type IQuizAttemptRepository interface {
	Create(ctx context.Context, attempt *entity.QuizAttempt) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.QuizAttempt, error)
	FindByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.QuizAttempt, error)
	FindByClientAttemptID(ctx context.Context, clientAttemptID string) (*entity.QuizAttempt, error)
	ListByEnrollmentAndVersion(ctx context.Context, enrollmentID, quizVersionID uuid.UUID) ([]entity.QuizAttempt, error)
	ListByEnrollmentID(ctx context.Context, enrollmentID uuid.UUID) ([]entity.QuizAttempt, error)
	NextAttemptNumber(ctx context.Context, enrollmentID, quizVersionID uuid.UUID) (int, error)
	Submit(ctx context.Context, attempt *entity.QuizAttempt) error
	CreateAnswers(ctx context.Context, answers []entity.QuizAttemptAnswer) error
	ListAnswersByAttemptID(ctx context.Context, attemptID uuid.UUID) ([]entity.QuizAttemptAnswer, error)
	CountSubmittedByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) (int64, error)
	AverageScoreByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) (*string, error)
}
