package request

import "time"

type CreateLearningSpaceRequest struct {
	Name        string  `json:"name" binding:"required,max=160"`
	Description *string `json:"description,omitempty"`
}

type UpdateLearningSpaceRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
}

type CreateJoinCodeRequest struct {
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	MaxUses   *int       `json:"max_uses,omitempty"`
}
