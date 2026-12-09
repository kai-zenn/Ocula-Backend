package request

import "encoding/json"

type CreateSubjectRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	Position    int     `json:"position"`
}

type UpdateSubjectRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Position    *int    `json:"position,omitempty"`
	Status      *string `json:"status,omitempty"`
}

type CreateTopicRequest struct {
	SubjectID   string  `json:"subject_id"`
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	Position    int     `json:"position"`
}

type UpdateTopicRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Position    *int    `json:"position,omitempty"`
	Status      *string `json:"status,omitempty"`
}

type CreateMaterialRequest struct {
	TopicID     string          `json:"topic_id"`
	Title       string          `json:"title"`
	Description *string         `json:"description,omitempty"`
	ContentJSON json.RawMessage `json:"content_json"`
	Position    int             `json:"position"`
}

type UpdateMaterialRequest struct {
	Title       *string         `json:"title,omitempty"`
	Description *string         `json:"description,omitempty"`
	ContentJSON json.RawMessage `json:"content_json,omitempty"`
	Position    *int            `json:"position,omitempty"`
}

type PublishMaterialRequest struct {
	Publish bool `json:"publish"`
}

type ArchiveMaterialRequest struct {
	Archive bool `json:"archive"`
}
