package entity

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type LearnerAccessibilitySettings struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey"`
	LearnerAccountID uuid.UUID `gorm:"type:uuid"`
	DwellTimeMS      *int
	TargetSize       *int
	FeedbackMode     *string
	AudioEnabled     bool
	TTSEnabled       bool
	CursorEnabled    bool
	UpdatedAt        time.Time
}

func (LearnerAccessibilitySettings) TableName() string { return "learner_accessibility_settings" }

type Device struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	InstallationID string
	DeviceModel    *string
	AndroidVersion *string
	AppVersion     *string
	LastSeenAt     *time.Time
	CreatedAt      time.Time
	RevokedAt      *time.Time
}

func (Device) TableName() string { return "devices" }

type CalibrationSession struct {
	ID                   uuid.UUID `gorm:"type:uuid;primaryKey"`
	LearnerAccountID     uuid.UUID `gorm:"type:uuid"`
	DeviceID             uuid.UUID `gorm:"type:uuid"`
	PerformedByAccountID uuid.UUID `gorm:"type:uuid"`
	ResultStatus         string
	SDKVersion           *string
	ResultMetrics        json.RawMessage `gorm:"type:jsonb"`
	SettingsSnapshot     json.RawMessage `gorm:"type:jsonb"`
	PerformedAt          time.Time
	CreatedAt            time.Time
}

func (CalibrationSession) TableName() string { return "calibration_sessions" }
