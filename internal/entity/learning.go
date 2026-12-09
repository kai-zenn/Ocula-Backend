package entity

import (
	"time"

	"github.com/google/uuid"
)

type LearningSpace struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	TeacherAccountID uuid.UUID `gorm:"type:uuid"`
	Name             string
	Description      *string
	Status           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (LearningSpace) TableName() string { return "learning_spaces" }

type SpaceJoinCode struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	LearningSpaceID uuid.UUID `gorm:"type:uuid"`
	CodeHash        string
	ExpiresAt       *time.Time
	MaxUses         *int
	UsageCount      int
	RevokedAt       *time.Time
	CreatedAt       time.Time
}

func (SpaceJoinCode) TableName() string { return "space_join_codes" }

type Enrollment struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	LearningSpaceID  uuid.UUID `gorm:"type:uuid"`
	StudentAccountID uuid.UUID `gorm:"type:uuid"`
	JoinCodeID       uuid.UUID `gorm:"type:uuid"`
	Status           string
	JoinedAt         time.Time
	EndedAt          *time.Time
	CreatedAt        time.Time
}

func (Enrollment) TableName() string { return "enrollments" }
