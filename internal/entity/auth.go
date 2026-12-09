package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleTeacher = "TEACHER"
	RoleStudent = "STUDENT"

	AccountStatusActive   = "ACTIVE"
	AccountStatusDisabled = "DISABLED"
)

type AuthSession struct {
	ID                  uuid.UUID  `gorm:"type:uuid;primaryKey"`
	FamilyID            uuid.UUID  `gorm:"type:uuid"`
	AccountID           uuid.UUID  `gorm:"type:uuid"`
	DeviceID            *uuid.UUID `gorm:"type:uuid"`
	DeviceLabel         *string
	RefreshTokenHash    string
	ExpiresAt           time.Time
	LastUsedAt          *time.Time
	RevokedAt           *time.Time
	ReplacedBySessionID *uuid.UUID `gorm:"type:uuid"`
	CreatedAt           time.Time
}

func (AuthSession) TableName() string { return "auth_sessions" }