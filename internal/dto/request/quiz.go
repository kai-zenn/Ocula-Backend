package request

import "encoding/json"

type CreateQuizRequest struct {
	Title       string  `json:"title" binding:"required,notblank,max=160"`
	Description *string `json:"description,omitempty"`
}

type UpdateQuizRequest struct {
	Title       *string `json:"title,omitempty" binding:"omitempty,notblank,max=160"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty" binding:"omitempty,oneof=ACTIVE ARCHIVED active archived"`
}

type CreateQuizVersionRequest struct {
	Instructions *string         `json:"instructions,omitempty"`
	SettingsJSON json.RawMessage `json:"settings_json,omitempty"`
}

type UpdateQuizVersionRequest struct {
	Instructions *string         `json:"instructions,omitempty"`
	SettingsJSON json.RawMessage `json:"settings_json,omitempty"`
}

type CreateQuizQuestionRequest struct {
	PromptJSON   json.RawMessage             `json:"prompt_json" binding:"required"`
	QuestionType string                      `json:"question_type,omitempty"`
	Points       *string                     `json:"points,omitempty"`
	Position     int                         `json:"position" binding:"min=0"`
	Options      []CreateAnswerOptionRequest `json:"options,omitempty" binding:"dive"`
}

type UpdateQuizQuestionRequest struct {
	PromptJSON   json.RawMessage `json:"prompt_json,omitempty"`
	QuestionType *string         `json:"question_type,omitempty"`
	Points       *string         `json:"points,omitempty"`
	Position     *int            `json:"position,omitempty" binding:"omitempty,min=0"`
}

type CreateAnswerOptionRequest struct {
	ContentJSON json.RawMessage `json:"content_json" binding:"required"`
	IsCorrect   bool            `json:"is_correct"`
	Position    int             `json:"position" binding:"min=0"`
}

type UpdateAnswerOptionRequest struct {
	ContentJSON json.RawMessage `json:"content_json,omitempty"`
	IsCorrect   *bool           `json:"is_correct,omitempty"`
	Position    *int            `json:"position,omitempty" binding:"omitempty,min=0"`
}

type StartQuizAttemptRequest struct {
	QuizVersionID   string `json:"quiz_version_id" binding:"required,uuid"`
	ClientAttemptID string `json:"client_attempt_id" binding:"required,notblank,max=128"`
}

type SubmittedQuizAnswer struct {
	QuestionID       string `json:"question_id" binding:"required,uuid"`
	SelectedOptionID string `json:"selected_option_id" binding:"required,uuid"`
}

type SubmitQuizAttemptRequest struct {
	Answers []SubmittedQuizAnswer `json:"answers" binding:"required,dive"`
}
