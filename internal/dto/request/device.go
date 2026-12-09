package request

import (
	"encoding/json"
	"time"
)

type UpdateAccessibilitySettingsRequest struct {
	DwellTimeMS   *int    `json:"dwell_time_ms,omitempty"`
	TargetSize    *int    `json:"target_size,omitempty"`
	FeedbackMode  *string `json:"feedback_mode,omitempty"`
	AudioEnabled  *bool   `json:"audio_enabled,omitempty"`
	TTSEnabled    *bool   `json:"tts_enabled,omitempty"`
	CursorEnabled *bool   `json:"cursor_enabled,omitempty"`
}

type RegisterDeviceRequest struct {
	InstallationID string  `json:"installation_id"`
	DeviceModel    *string `json:"device_model,omitempty"`
	AndroidVersion *string `json:"android_version,omitempty"`
	AppVersion     *string `json:"app_version,omitempty"`
}

type CreateCalibrationSessionRequest struct {
	LearnerAccountID string          `json:"learner_account_id"`
	DeviceID         string          `json:"device_id"`
	ResultStatus     string          `json:"result_status"`
	SDKVersion       *string         `json:"sdk_version,omitempty"`
	ResultMetrics    json.RawMessage `json:"result_metrics"`
	SettingsSnapshot json.RawMessage `json:"settings_snapshot"`
	PerformedAt      time.Time       `json:"performed_at"`
}
