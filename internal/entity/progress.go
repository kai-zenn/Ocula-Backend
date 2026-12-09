package entity

import (
	"time"

	"github.com/google/uuid"
)

type MaterialProgress struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	EnrollmentID   uuid.UUID `gorm:"type:uuid"`
	MaterialID     uuid.UUID `gorm:"type:uuid"`
	Status         string
	FirstOpenedAt  *time.Time
	LastAccessedAt *time.Time
	CompletedAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (MaterialProgress) TableName() string { return "material_progress" }

type QuizAttempt struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	EnrollmentID    uuid.UUID `gorm:"type:uuid"`
	QuizVersionID   uuid.UUID `gorm:"type:uuid"`
	AttemptNumber   int
	ClientAttemptID string
	Status          string
	Score           *string
	MaxScore        *string
	StartedAt       time.Time
	SubmittedAt     *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (QuizAttempt) TableName() string { return "quiz_attempts" }

type QuizAttemptAnswer struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	AttemptID        uuid.UUID `gorm:"type:uuid"`
	QuestionID       uuid.UUID `gorm:"type:uuid"`
	SelectedOptionID uuid.UUID `gorm:"type:uuid"`
	IsCorrect        bool
	PointsAwarded    string
	AnsweredAt       time.Time
	CreatedAt        time.Time
}

func (QuizAttemptAnswer) TableName() string { return "quiz_attempt_answers" }
