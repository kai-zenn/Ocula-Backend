package response

import (
	"time"

	"github.com/google/uuid"
)

type LearningSpaceResponse struct {
	ID               uuid.UUID `json:"id"`
	TeacherAccountID uuid.UUID `json:"teacher_account_id"`
	Name             string    `json:"name"`
	Description      *string   `json:"description,omitempty"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type JoinCodeResponse struct {
	ID              uuid.UUID  `json:"id"`
	LearningSpaceID uuid.UUID  `json:"learning_space_id"`
	Code            string     `json:"code,omitempty"`
	ExpiresAt       *time.Time `json:"expires_at,omitempty"`
	MaxUses         *int       `json:"max_uses,omitempty"`
	UsageCount      int        `json:"usage_count"`
	RevokedAt       *time.Time `json:"revoked_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}
