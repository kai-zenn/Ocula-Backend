package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

// SUBJECT REPOSITORY
type subjectRepo struct {
	db *gorm.DB
}

func NewSubjectRepository(db *gorm.DB) repository.ISubjectRepository {
	return &subjectRepo{db: db}
}

func (r *subjectRepo) Create(ctx context.Context, subject *entity.Subject) error {
	return mapErr(r.db.WithContext(ctx).Create(subject).Error)
}

func (r *subjectRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Subject, error) {
	var subject entity.Subject
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&subject).Error; err != nil {
		return nil, mapErr(err)
	}
	return &subject, nil
}

func (r *subjectRepo) ListByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) ([]entity.Subject, error) {
	subjects := make([]entity.Subject, 0)
	if err := r.db.WithContext(ctx).
		Where("learning_space_id = ?", spaceID).
		Order("position ASC, created_at ASC").
		Find(&subjects).Error; err != nil {
		return nil, err
	}
	return subjects, nil
}

func (r *subjectRepo) ListActiveByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) ([]entity.Subject, error) {
	subjects := make([]entity.Subject, 0)
	if err := r.db.WithContext(ctx).
		Where("learning_space_id = ? AND status = ?", spaceID, "ACTIVE").
		Order("position ASC, created_at ASC").
		Find(&subjects).Error; err != nil {
		return nil, err
	}
	return subjects, nil
}

func (r *subjectRepo) Update(ctx context.Context, subject *entity.Subject) error {
	res := r.db.WithContext(ctx).
		Model(&entity.Subject{}).
		Where("id = ?", subject.ID).
		Updates(map[string]any{
			"title":       subject.Title,
			"description": subject.Description,
			"position":    subject.Position,
			"status":      subject.Status,
			"updated_at":  subject.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// TOPIC REPOSITORY
type topicRepo struct {
	db *gorm.DB
}

func NewTopicRepository(db *gorm.DB) repository.ITopicRepository {
	return &topicRepo{db: db}
}

func (r *topicRepo) Create(ctx context.Context, topic *entity.Topic) error {
	return mapErr(r.db.WithContext(ctx).Create(topic).Error)
}

func (r *topicRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Topic, error) {
	var topic entity.Topic
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&topic).Error; err != nil {
		return nil, mapErr(err)
	}
	return &topic, nil
}

func (r *topicRepo) ListBySubjectID(ctx context.Context, subjectID uuid.UUID) ([]entity.Topic, error) {
	topics := make([]entity.Topic, 0)
	if err := r.db.WithContext(ctx).
		Where("subject_id = ?", subjectID).
		Order("position ASC, created_at ASC").
		Find(&topics).Error; err != nil {
		return nil, err
	}
	return topics, nil
}

func (r *topicRepo) ListActiveBySubjectID(ctx context.Context, subjectID uuid.UUID) ([]entity.Topic, error) {
	topics := make([]entity.Topic, 0)
	if err := r.db.WithContext(ctx).
		Where("subject_id = ? AND status = ?", subjectID, "ACTIVE").
		Order("position ASC, created_at ASC").
		Find(&topics).Error; err != nil {
		return nil, err
	}
	return topics, nil
}

func (r *topicRepo) Update(ctx context.Context, topic *entity.Topic) error {
	res := r.db.WithContext(ctx).
		Model(&entity.Topic{}).
		Where("id = ?", topic.ID).
		Updates(map[string]any{
			"title":       topic.Title,
			"description": topic.Description,
			"position":    topic.Position,
			"status":      topic.Status,
			"updated_at":  topic.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// MATERIAL REPOSITORY
type materialRepo struct {
	db *gorm.DB
}

func NewMaterialRepository(db *gorm.DB) repository.IMaterialRepository {
	return &materialRepo{db: db}
}

func (r *materialRepo) Create(ctx context.Context, material *entity.Material) error {
	return mapErr(r.db.WithContext(ctx).Create(material).Error)
}

func (r *materialRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Material, error) {
	var material entity.Material
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&material).Error; err != nil {
		return nil, mapErr(err)
	}
	return &material, nil
}

func (r *materialRepo) ListByTopicID(ctx context.Context, topicID uuid.UUID) ([]entity.Material, error) {
	materials := make([]entity.Material, 0)
	if err := r.db.WithContext(ctx).
		Where("topic_id = ?", topicID).
		Order("position ASC, created_at ASC").
		Find(&materials).Error; err != nil {
		return nil, err
	}
	return materials, nil
}

func (r *materialRepo) ListPublishedByTopicID(ctx context.Context, topicID uuid.UUID) ([]entity.Material, error) {
	materials := make([]entity.Material, 0)
	if err := r.db.WithContext(ctx).
		Where("topic_id = ? AND publication_status = ?", topicID, "PUBLISHED").
		Order("position ASC, created_at ASC").
		Find(&materials).Error; err != nil {
		return nil, err
	}
	return materials, nil
}

func (r *materialRepo) Update(ctx context.Context, material *entity.Material) error {
	res := r.db.WithContext(ctx).
		Model(&entity.Material{}).
		Where("id = ?", material.ID).
		Updates(map[string]any{
			"title":              material.Title,
			"description":        material.Description,
			"content_json":       material.ContentJSON,
			"position":           material.Position,
			"publication_status": material.PublicationStatus,
			"published_at":       material.PublishedAt,
			"updated_at":         material.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *materialRepo) Publish(ctx context.Context, id uuid.UUID, publishedAt time.Time) error {
	res := r.db.WithContext(ctx).
		Model(&entity.Material{}).
		Where("id = ? AND publication_status = ?", id, "DRAFT").
		Updates(map[string]any{
			"publication_status": "PUBLISHED",
			"published_at":       publishedAt,
			"updated_at":         publishedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrConflict
	}
	return nil
}

var (
	_ repository.ISubjectRepository  = (*subjectRepo)(nil)
	_ repository.ITopicRepository    = (*topicRepo)(nil)
	_ repository.IMaterialRepository = (*materialRepo)(nil)
)
