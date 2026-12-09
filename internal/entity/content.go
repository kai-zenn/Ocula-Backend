package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Subject struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	LearningSpaceID uuid.UUID `gorm:"type:uuid"`
	Title           string
	Description     *string
	Position        int
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (Subject) TableName() string { return "subjects" }

type Topic struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	SubjectID   uuid.UUID `gorm:"type:uuid"`
	Title       string
	Description *string
	Position    int
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Topic) TableName() string { return "topics" }

type Material struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey"`
	TopicID           uuid.UUID `gorm:"type:uuid"`
	Title             string
	Description       *string
	ContentJSON       json.RawMessage `gorm:"type:jsonb"`
	Position          int
	PublicationStatus string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	PublishedAt       *time.Time
}

func (Material) TableName() string { return "materials" }

type Quiz struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	TopicID     uuid.UUID `gorm:"type:uuid"`
	Title       string
	Description *string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Quiz) TableName() string { return "quizzes" }

type QuizVersion struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	QuizID        uuid.UUID `gorm:"type:uuid"`
	VersionNumber int
	Instructions  *string
	SettingsJSON  json.RawMessage `gorm:"type:jsonb"`
	Status        string
	CreatedAt     time.Time
	PublishedAt   *time.Time
}

func (QuizVersion) TableName() string { return "quiz_versions" }

type QuizQuestion struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey"`
	QuizVersionID uuid.UUID       `gorm:"type:uuid"`
	PromptJSON    json.RawMessage `gorm:"type:jsonb"`
	QuestionType  string
	Points        string
	Position      int
	CreatedAt     time.Time
}

func (QuizQuestion) TableName() string { return "quiz_questions" }

type QuizOption struct {
	ID          uuid.UUID       `gorm:"type:uuid;primaryKey"`
	QuestionID  uuid.UUID       `gorm:"type:uuid"`
	ContentJSON json.RawMessage `gorm:"type:jsonb"`
	IsCorrect   bool
	Position    int
	CreatedAt   time.Time
}

func (QuizOption) TableName() string { return "quiz_options" }
