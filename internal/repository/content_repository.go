package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/entity"
)

type ISubjectRepository interface {
	Create(ctx context.Context, subject *entity.Subject) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Subject, error)
	ListByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) ([]entity.Subject, error)
	ListActiveByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) ([]entity.Subject, error)
	Update(ctx context.Context, subject *entity.Subject) error
}

type ITopicRepository interface {
	Create(ctx context.Context, topic *entity.Topic) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Topic, error)
	ListBySubjectID(ctx context.Context, subjectID uuid.UUID) ([]entity.Topic, error)
	ListActiveBySubjectID(ctx context.Context, subjectID uuid.UUID) ([]entity.Topic, error)
	Update(ctx context.Context, topic *entity.Topic) error
}

type IMaterialRepository interface {
	Create(ctx context.Context, material *entity.Material) error
	FindByID(ctx context.Context, id uuid.UUID) (*entity.Material, error)
	ListByTopicID(ctx context.Context, topicID uuid.UUID) ([]entity.Material, error)
	ListPublishedByTopicID(ctx context.Context, topicID uuid.UUID) ([]entity.Material, error)
	Update(ctx context.Context, material *entity.Material) error
	Publish(ctx context.Context, id uuid.UUID, publishedAt time.Time) error
}
