package response

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type StudentQuizOptionResponse struct {
	ID          uuid.UUID       `json:"id"`
	ContentJSON json.RawMessage `json:"content_json"`
	Position    int             `json:"position"`
}

type TeacherQuizOptionResponse struct {
	ID          uuid.UUID       `json:"id"`
	ContentJSON json.RawMessage `json:"content_json"`
	IsCorrect   bool            `json:"is_correct"`
	Position    int             `json:"position"`
}

type StudentQuizQuestionResponse struct {
	ID           uuid.UUID                   `json:"id"`
	PromptJSON   json.RawMessage             `json:"prompt_json"`
	QuestionType string                      `json:"question_type"`
	Points       string                      `json:"points"`
	Position     int                         `json:"position"`
	Options      []StudentQuizOptionResponse `json:"options"`
}

type TeacherQuizQuestionResponse struct {
	ID           uuid.UUID                   `json:"id"`
	PromptJSON   json.RawMessage             `json:"prompt_json"`
	QuestionType string                      `json:"question_type"`
	Points       string                      `json:"points"`
	Position     int                         `json:"position"`
	Options      []TeacherQuizOptionResponse `json:"options"`
}

type QuizResponse struct {
	ID          uuid.UUID `json:"id"`
	TopicID     uuid.UUID `json:"topic_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type QuizVersionSummaryResponse struct {
	ID            uuid.UUID  `json:"id"`
	QuizID        uuid.UUID  `json:"quiz_id"`
	VersionNumber int        `json:"version_number"`
	Status        string     `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
}

type TeacherQuizDetailResponse struct {
	QuizResponse
	Versions []QuizVersionSummaryResponse `json:"versions"`
}

type StudentQuizSummaryResponse struct {
	ID                 uuid.UUID `json:"id"`
	TopicID            uuid.UUID `json:"topic_id"`
	Title              string    `json:"title"`
	Description        *string   `json:"description,omitempty"`
	PublishedVersionID uuid.UUID `json:"published_version_id"`
	VersionNumber      int       `json:"version_number"`
}

type StudentQuizVersionResponse struct {
	ID            uuid.UUID                     `json:"id"`
	QuizID        uuid.UUID                     `json:"quiz_id"`
	VersionNumber int                           `json:"version_number"`
	Instructions  *string                       `json:"instructions,omitempty"`
	SettingsJSON  json.RawMessage               `json:"settings_json"`
	Questions     []StudentQuizQuestionResponse `json:"questions"`
}

type TeacherQuizVersionResponse struct {
	ID            uuid.UUID                     `json:"id"`
	QuizID        uuid.UUID                     `json:"quiz_id"`
	VersionNumber int                           `json:"version_number"`
	Instructions  *string                       `json:"instructions,omitempty"`
	SettingsJSON  json.RawMessage               `json:"settings_json"`
	Status        string                        `json:"status"`
	CreatedAt     time.Time                     `json:"created_at"`
	PublishedAt   *time.Time                    `json:"published_at,omitempty"`
	Questions     []TeacherQuizQuestionResponse `json:"questions"`
}

type QuizAttemptResultResponse struct {
	ID              uuid.UUID  `json:"id"`
	EnrollmentID    uuid.UUID  `json:"enrollment_id"`
	QuizVersionID   uuid.UUID  `json:"quiz_version_id"`
	AttemptNumber   int        `json:"attempt_number"`
	ClientAttemptID string     `json:"client_attempt_id"`
	Status          string     `json:"status"`
	Score           *string    `json:"score,omitempty"`
	MaxScore        *string    `json:"max_score,omitempty"`
	StartedAt       time.Time  `json:"started_at"`
	SubmittedAt     *time.Time `json:"submitted_at,omitempty"`
}

type TeacherQuestionResultResponse struct {
	QuestionID       uuid.UUID  `json:"question_id"`
	SelectedOptionID *uuid.UUID `json:"selected_option_id,omitempty"`
	CorrectOptionID  *uuid.UUID `json:"correct_option_id,omitempty"`
	IsCorrect        *bool      `json:"is_correct,omitempty"`
	PointsAwarded    string     `json:"points_awarded"`
}

type QuizAttemptHistoryResponse struct {
	Attempt         QuizAttemptResultResponse       `json:"attempt"`
	QuestionResults []TeacherQuestionResultResponse `json:"question_results,omitempty"`
}
