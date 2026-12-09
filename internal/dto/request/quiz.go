package request

import "encoding/json"

type CreateQuizRequest struct {
	TopicID     string  `json:"topic_id"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
}

type UpdateQuizRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
}

type CreateQuizVersionRequest struct {
	Instructions *string         `json:"instructions,omitempty"`
	SettingsJSON json.RawMessage `json:"settings_json"`
}

type UpdateQuizVersionRequest struct {
	Instructions *string         `json:"instructions,omitempty"`
	SettingsJSON json.RawMessage `json:"settings_json,omitempty"`
}

type PublishQuizVersionRequest struct {
	Published bool `json:"published"`
}

type CreateQuizQuestionRequest struct {
	PromptJSON   json.RawMessage `json:"prompt_json"`
	QuestionType string          `json:"question_type"`
	Points       string          `json:"points"`
	Position     int             `json:"position"`
}

type UpdateQuizQuestionRequest struct {
	PromptJSON   json.RawMessage `json:"prompt_json,omitempty"`
	QuestionType *string         `json:"question_type,omitempty"`
	Points       *string         `json:"points,omitempty"`
	Position     *int            `json:"position,omitempty"`
}

type CreateAnswerOptionRequest struct {
	ContentJSON json.RawMessage `json:"content_json"`
	IsCorrect   bool            `json:"is_correct,omitempty"`
	Position    int             `json:"position"`
}

type UpdateAnswerOptionRequest struct {
	ContentJSON json.RawMessage `json:"content_json,omitempty"`
	IsCorrect   *bool           `json:"is_correct,omitempty"`
	Position    *int            `json:"position,omitempty"`
}

type StartQuizAttemptRequest struct {
	EnrollmentID    string `json:"enrollment_id"`
	QuizVersionID   string `json:"quiz_version_id"`
	ClientAttemptID string `json:"client_attempt_id"`
}

type SubmittedQuizAnswer struct {
	QuestionID       string `json:"question_id"`
	SelectedOptionID string `json:"selected_option_id"`
}

type SubmitQuizAttemptRequest struct {
	AttemptID string                `json:"attempt_id"`
	Answers   []SubmittedQuizAnswer `json:"answers"`
}
