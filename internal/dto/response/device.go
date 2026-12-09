package response

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AccessibilitySettingsResponse struct {
	LearnerAccountID uuid.UUID `json:"learner_account_id"`
	DwellTimeMS      *int      `json:"dwell_time_ms,omitempty"`
	TargetSize       *int      `json:"target_size,omitempty"`
	FeedbackMode     *string   `json:"feedback_mode,omitempty"`
	AudioEnabled     bool      `json:"audio_enabled"`
	TTSEnabled       bool      `json:"tts_enabled"`
	CursorEnabled    bool      `json:"cursor_enabled"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type DeviceResponse struct {
	ID             uuid.UUID  `json:"id"`
	InstallationID string     `json:"installation_id"`
	DeviceModel    *string    `json:"device_model,omitempty"`
	AndroidVersion *string    `json:"android_version,omitempty"`
	AppVersion     *string    `json:"app_version,omitempty"`
	LastSeenAt     *time.Time `json:"last_seen_at,omitempty"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
type CalibrationResultResponse struct {
	ID                   uuid.UUID       `json:"id"`
	LearnerAccountID     uuid.UUID       `json:"learner_account_id"`
	DeviceID             uuid.UUID       `json:"device_id"`
	PerformedByAccountID uuid.UUID       `json:"performed_by_account_id"`
	ResultStatus         string          `json:"result_status"`
	SDKVersion           *string         `json:"sdk_version,omitempty"`
	ResultMetrics        json.RawMessage `json:"result_metrics"`
	SettingsSnapshot     json.RawMessage `json:"settings_snapshot"`
	PerformedAt          time.Time       `json:"performed_at"`
	CreatedAt            time.Time       `json:"created_at"`
}

type CalibrationHistoryResponse struct {
	Sessions []CalibrationResultResponse `json:"sessions"`
}
