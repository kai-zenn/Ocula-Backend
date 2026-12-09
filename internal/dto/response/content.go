package response

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type SubjectResponse struct {
	ID              uuid.UUID `json:"id"`
	LearningSpaceID uuid.UUID `json:"learning_space_id"`
	Title           string    `json:"title"`
	Description     *string   `json:"description,omitempty"`
	Position        int       `json:"position"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type TopicResponse struct {
	ID          uuid.UUID `json:"id"`
	SubjectID   uuid.UUID `json:"subject_id"`
	Title       string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	Position    int       `json:"position"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MaterialResponse struct {
	ID                uuid.UUID       `json:"id"`
	TopicID           uuid.UUID       `json:"topic_id"`
	Title             string          `json:"title"`
	Description       *string         `json:"description,omitempty"`
	ContentJSON       json.RawMessage `json:"content_json"`
	Position          int             `json:"position"`
	PublicationStatus string          `json:"publication_status"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
	PublishedAt       *time.Time      `json:"published_at,omitempty"`
}
