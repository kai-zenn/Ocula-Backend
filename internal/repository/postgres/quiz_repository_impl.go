package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/repository"
)

type quizRepo struct {
	db *gorm.DB
}

func NewQuizRepository(db *gorm.DB) repository.IQuizRepository {
	return &quizRepo{db: db}
}

func (r *quizRepo) Create(ctx context.Context, quiz *entity.Quiz) error {
	return mapErr(r.db.WithContext(ctx).Create(quiz).Error)
}

func (r *quizRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.Quiz, error) {
	var quiz entity.Quiz
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&quiz).Error; err != nil {
		return nil, mapErr(err)
	}
	return &quiz, nil
}

func (r *quizRepo) ListByTopicID(ctx context.Context, topicID uuid.UUID) ([]entity.Quiz, error) {
	quizzes := make([]entity.Quiz, 0)
	if err := r.db.WithContext(ctx).
		Where("topic_id = ?", topicID).
		Order("created_at DESC").
		Find(&quizzes).Error; err != nil {
		return nil, err
	}
	return quizzes, nil
}

func (r *quizRepo) ListPublishedByTopicID(ctx context.Context, topicID uuid.UUID) ([]entity.Quiz, error) {
	quizzes := make([]entity.Quiz, 0)
	if err := r.db.WithContext(ctx).
		Where("topic_id = ? AND status = ? AND EXISTS (SELECT 1 FROM quiz_versions qv WHERE qv.quiz_id = quizzes.id AND qv.status = ?)", topicID, "ACTIVE", "PUBLISHED").
		Order("created_at DESC").
		Find(&quizzes).Error; err != nil {
		return nil, err
	}
	return quizzes, nil
}

func (r *quizRepo) Update(ctx context.Context, quiz *entity.Quiz) error {
	res := r.db.WithContext(ctx).
		Model(&entity.Quiz{}).
		Where("id = ?", quiz.ID).
		Updates(map[string]any{
			"title":       quiz.Title,
			"description": quiz.Description,
			"status":      quiz.Status,
			"updated_at":  quiz.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

type quizVersionRepo struct {
	db *gorm.DB
}

func NewQuizVersionRepository(db *gorm.DB) repository.IQuizVersionRepository {
	return &quizVersionRepo{db: db}
}

func (r *quizVersionRepo) Create(ctx context.Context, version *entity.QuizVersion) error {
	return mapErr(r.db.WithContext(ctx).Create(version).Error)
}

func (r *quizVersionRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.QuizVersion, error) {
	var version entity.QuizVersion
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&version).Error; err != nil {
		return nil, mapErr(err)
	}
	return &version, nil
}

func (r *quizVersionRepo) FindLatestPublishedByQuizID(ctx context.Context, quizID uuid.UUID) (*entity.QuizVersion, error) {
	var version entity.QuizVersion
	if err := r.db.WithContext(ctx).
		Where("quiz_id = ? AND status = ?", quizID, "PUBLISHED").
		Order("version_number DESC").
		Take(&version).Error; err != nil {
		return nil, mapErr(err)
	}
	return &version, nil
}

func (r *quizVersionRepo) FindDraftByQuizID(ctx context.Context, quizID uuid.UUID) (*entity.QuizVersion, error) {
	var version entity.QuizVersion
	if err := r.db.WithContext(ctx).
		Where("quiz_id = ? AND status = ?", quizID, "DRAFT").
		Take(&version).Error; err != nil {
		return nil, mapErr(err)
	}
	return &version, nil
}

func (r *quizVersionRepo) ListByQuizID(ctx context.Context, quizID uuid.UUID) ([]entity.QuizVersion, error) {
	versions := make([]entity.QuizVersion, 0)
	if err := r.db.WithContext(ctx).
		Where("quiz_id = ?", quizID).
		Order("version_number DESC").
		Find(&versions).Error; err != nil {
		return nil, err
	}
	return versions, nil
}

func (r *quizVersionRepo) NextVersionNumber(ctx context.Context, quizID uuid.UUID) (int, error) {
	var next int
	if err := r.db.WithContext(ctx).
		Model(&entity.QuizVersion{}).
		Select("COALESCE(MAX(version_number), 0) + 1").
		Where("quiz_id = ?", quizID).
		Scan(&next).Error; err != nil {
		return 0, err
	}
	return next, nil
}

func (r *quizVersionRepo) Update(ctx context.Context, version *entity.QuizVersion) error {
	res := r.db.WithContext(ctx).
		Model(&entity.QuizVersion{}).
		Where("id = ? AND status = ?", version.ID, "DRAFT").
		Updates(map[string]any{
			"instructions":  version.Instructions,
			"settings_json": version.SettingsJSON,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrConflict
	}
	return nil
}

func (r *quizVersionRepo) Publish(ctx context.Context, versionID uuid.UUID, publishedAt time.Time) error {
	res := r.db.WithContext(ctx).
		Model(&entity.QuizVersion{}).
		Where("id = ? AND status = ?", versionID, "DRAFT").
		Updates(map[string]any{
			"status":       "PUBLISHED",
			"published_at": publishedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrConflict
	}
	return nil
}

type quizQuestionRepo struct {
	db *gorm.DB
}

func NewQuizQuestionRepository(db *gorm.DB) repository.IQuizQuestionRepository {
	return &quizQuestionRepo{db: db}
}

func (r *quizQuestionRepo) Create(ctx context.Context, question *entity.QuizQuestion) error {
	return mapErr(r.db.WithContext(ctx).Create(question).Error)
}

func (r *quizQuestionRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.QuizQuestion, error) {
	var question entity.QuizQuestion
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&question).Error; err != nil {
		return nil, mapErr(err)
	}
	return &question, nil
}

func (r *quizQuestionRepo) ListByVersionID(ctx context.Context, versionID uuid.UUID) ([]entity.QuizQuestion, error) {
	questions := make([]entity.QuizQuestion, 0)
	if err := r.db.WithContext(ctx).
		Where("quiz_version_id = ?", versionID).
		Order("position ASC, created_at ASC").
		Find(&questions).Error; err != nil {
		return nil, err
	}
	return questions, nil
}

func (r *quizQuestionRepo) Update(ctx context.Context, question *entity.QuizQuestion) error {
	res := r.db.WithContext(ctx).
		Model(&entity.QuizQuestion{}).
		Where("id = ?", question.ID).
		Updates(map[string]any{
			"prompt_json":   question.PromptJSON,
			"question_type": question.QuestionType,
			"points":        question.Points,
			"position":      question.Position,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *quizQuestionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.QuizQuestion{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

type quizOptionRepo struct {
	db *gorm.DB
}

func NewQuizOptionRepository(db *gorm.DB) repository.IQuizOptionRepository {
	return &quizOptionRepo{db: db}
}

func (r *quizOptionRepo) Create(ctx context.Context, option *entity.QuizOption) error {
	return mapErr(r.db.WithContext(ctx).Create(option).Error)
}

func (r *quizOptionRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.QuizOption, error) {
	var option entity.QuizOption
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&option).Error; err != nil {
		return nil, mapErr(err)
	}
	return &option, nil
}

func (r *quizOptionRepo) ListByQuestionID(ctx context.Context, questionID uuid.UUID) ([]entity.QuizOption, error) {
	options := make([]entity.QuizOption, 0)
	if err := r.db.WithContext(ctx).
		Where("question_id = ?", questionID).
		Order("position ASC, created_at ASC").
		Find(&options).Error; err != nil {
		return nil, err
	}
	return options, nil
}

func (r *quizOptionRepo) ListByQuestionIDs(ctx context.Context, questionIDs []uuid.UUID) ([]entity.QuizOption, error) {
	options := make([]entity.QuizOption, 0)
	if len(questionIDs) == 0 {
		return options, nil
	}
	if err := r.db.WithContext(ctx).
		Where("question_id IN ?", questionIDs).
		Order("position ASC, created_at ASC").
		Find(&options).Error; err != nil {
		return nil, err
	}
	return options, nil
}

func (r *quizOptionRepo) Update(ctx context.Context, option *entity.QuizOption) error {
	res := r.db.WithContext(ctx).
		Model(&entity.QuizOption{}).
		Where("id = ?", option.ID).
		Updates(map[string]any{
			"content_json": option.ContentJSON,
			"is_correct":   option.IsCorrect,
			"position":     option.Position,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *quizOptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("id = ?", id).Delete(&entity.QuizOption{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *quizOptionRepo) DeleteByQuestionID(ctx context.Context, questionID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("question_id = ?", questionID).Delete(&entity.QuizOption{}).Error
}

type quizAttemptRepo struct {
	db *gorm.DB
}

func NewQuizAttemptRepository(db *gorm.DB) repository.IQuizAttemptRepository {
	return &quizAttemptRepo{db: db}
}

func (r *quizAttemptRepo) Create(ctx context.Context, attempt *entity.QuizAttempt) error {
	return mapErr(r.db.WithContext(ctx).Create(attempt).Error)
}

func (r *quizAttemptRepo) FindByID(ctx context.Context, id uuid.UUID) (*entity.QuizAttempt, error) {
	var attempt entity.QuizAttempt
	if err := r.db.WithContext(ctx).Where("id = ?", id).Take(&attempt).Error; err != nil {
		return nil, mapErr(err)
	}
	return &attempt, nil
}

func (r *quizAttemptRepo) FindByIDForUpdate(ctx context.Context, id uuid.UUID) (*entity.QuizAttempt, error) {
	var attempt entity.QuizAttempt
	if err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		Take(&attempt).Error; err != nil {
		return nil, mapErr(err)
	}
	return &attempt, nil
}

func (r *quizAttemptRepo) FindByClientAttemptID(ctx context.Context, clientAttemptID string) (*entity.QuizAttempt, error) {
	var attempt entity.QuizAttempt
	if err := r.db.WithContext(ctx).Where("client_attempt_id = ?", clientAttemptID).Take(&attempt).Error; err != nil {
		return nil, mapErr(err)
	}
	return &attempt, nil
}

func (r *quizAttemptRepo) ListByEnrollmentAndVersion(ctx context.Context, enrollmentID, quizVersionID uuid.UUID) ([]entity.QuizAttempt, error) {
	attempts := make([]entity.QuizAttempt, 0)
	if err := r.db.WithContext(ctx).
		Where("enrollment_id = ? AND quiz_version_id = ?", enrollmentID, quizVersionID).
		Order("attempt_number ASC").
		Find(&attempts).Error; err != nil {
		return nil, err
	}
	return attempts, nil
}

func (r *quizAttemptRepo) ListByEnrollmentID(ctx context.Context, enrollmentID uuid.UUID) ([]entity.QuizAttempt, error) {
	attempts := make([]entity.QuizAttempt, 0)
	if err := r.db.WithContext(ctx).
		Where("enrollment_id = ?", enrollmentID).
		Order("started_at DESC").
		Find(&attempts).Error; err != nil {
		return nil, err
	}
	return attempts, nil
}

func (r *quizAttemptRepo) NextAttemptNumber(ctx context.Context, enrollmentID, quizVersionID uuid.UUID) (int, error) {
	var next int
	if err := r.db.WithContext(ctx).
		Model(&entity.QuizAttempt{}).
		Select("COALESCE(MAX(attempt_number), 0) + 1").
		Where("enrollment_id = ? AND quiz_version_id = ?", enrollmentID, quizVersionID).
		Scan(&next).Error; err != nil {
		return 0, err
	}
	return next, nil
}

func (r *quizAttemptRepo) Submit(ctx context.Context, attempt *entity.QuizAttempt) error {
	res := r.db.WithContext(ctx).
		Model(&entity.QuizAttempt{}).
		Where("id = ? AND status = ?", attempt.ID, "IN_PROGRESS").
		Updates(map[string]any{
			"status":       "SUBMITTED",
			"score":        attempt.Score,
			"max_score":    attempt.MaxScore,
			"submitted_at": attempt.SubmittedAt,
			"updated_at":   attempt.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return repository.ErrConflict
	}
	return nil
}

func (r *quizAttemptRepo) CreateAnswers(ctx context.Context, answers []entity.QuizAttemptAnswer) error {
	if len(answers) == 0 {
		return nil
	}
	return mapErr(r.db.WithContext(ctx).Create(&answers).Error)
}

func (r *quizAttemptRepo) ListAnswersByAttemptID(ctx context.Context, attemptID uuid.UUID) ([]entity.QuizAttemptAnswer, error) {
	answers := make([]entity.QuizAttemptAnswer, 0)
	if err := r.db.WithContext(ctx).
		Where("attempt_id = ?", attemptID).
		Order("created_at ASC").
		Find(&answers).Error; err != nil {
		return nil, err
	}
	return answers, nil
}

func (r *quizAttemptRepo) CountSubmittedByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&entity.QuizAttempt{}).
		Joins("INNER JOIN enrollments e ON e.id = quiz_attempts.enrollment_id").
		Where("e.learning_space_id = ? AND quiz_attempts.status = ?", spaceID, "SUBMITTED").
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *quizAttemptRepo) AverageScoreByLearningSpaceID(ctx context.Context, spaceID uuid.UUID) (*string, error) {
	var avg *string
	if err := r.db.WithContext(ctx).
		Model(&entity.QuizAttempt{}).
		Select("TO_CHAR(AVG(quiz_attempts.score), 'FM999999990.000')").
		Joins("INNER JOIN enrollments e ON e.id = quiz_attempts.enrollment_id").
		Where("e.learning_space_id = ? AND quiz_attempts.status = ? AND quiz_attempts.score IS NOT NULL", spaceID, "SUBMITTED").
		Scan(&avg).Error; err != nil {
		return nil, err
	}
	return avg, nil
}

var (
	_ repository.IQuizRepository         = (*quizRepo)(nil)
	_ repository.IQuizVersionRepository  = (*quizVersionRepo)(nil)
	_ repository.IQuizQuestionRepository = (*quizQuestionRepo)(nil)
	_ repository.IQuizOptionRepository   = (*quizOptionRepo)(nil)
	_ repository.IQuizAttemptRepository  = (*quizAttemptRepo)(nil)
)
