package response

import (
	"time"

	"github.com/google/uuid"
)

type MaterialProgressResponse struct {
	ID             uuid.UUID  `json:"id"`
	EnrollmentID   uuid.UUID  `json:"enrollment_id"`
	MaterialID     uuid.UUID  `json:"material_id"`
	Status         string     `json:"status"`
	FirstOpenedAt  *time.Time `json:"first_opened_at,omitempty"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type MaterialCompletionResponse struct {
	MaterialID     uuid.UUID  `json:"material_id"`
	Status         string     `json:"status"`
	FirstOpenedAt  *time.Time `json:"first_opened_at,omitempty"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
}

type StudentLearningProgressResponse struct {
	EnrollmentID    uuid.UUID                    `json:"enrollment_id"`
	LearningSpaceID uuid.UUID                    `json:"learning_space_id"`
	Materials       []MaterialCompletionResponse `json:"materials"`
	Attempts        []QuizAttemptResultResponse  `json:"quiz_attempts"`
}

type TeacherLearningProgressResponse struct {
	Student    AccountResponse              `json:"student"`
	Enrollment EnrollmentResponse           `json:"enrollment"`
	Materials  []MaterialCompletionResponse `json:"materials"`
	Attempts   []QuizAttemptHistoryResponse `json:"quiz_attempts"`
}

type LearningSpaceProgressSummaryResponse struct {
	LearningSpaceID     uuid.UUID `json:"learning_space_id"`
	StudentCount        int       `json:"student_count"`
	MaterialCompletions int       `json:"material_completions"`
	QuizAttempts        int       `json:"quiz_attempts"`
	AverageScore        *string   `json:"average_score,omitempty"`
}
