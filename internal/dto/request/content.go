package request

import (
	"bytes"
	"encoding/json"
)

type Nullable[T any] struct {
	Set   bool
	Valid bool
	Value T
}

func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	n.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		n.Valid = false
		var zero T
		n.Value = zero
		return nil
	}
	n.Valid = true
	return json.Unmarshal(data, &n.Value)
}

type CreateSubjectRequest struct {
	Title       string  `json:"title" binding:"required,notblank,max=160"`
	Description *string `json:"description,omitempty"`
	Position    int     `json:"position" binding:"min=0"`
}

type UpdateSubjectRequest struct {
	Title       *string          `json:"title,omitempty" binding:"omitempty,notblank,max=160"`
	Description Nullable[string] `json:"description,omitempty"`
	Position    *int             `json:"position,omitempty" binding:"omitempty,min=0"`
	Status      *string          `json:"status,omitempty" binding:"omitempty,oneof=ACTIVE ARCHIVED"`
}

type CreateTopicRequest struct {
	Title       string  `json:"title" binding:"required,notblank,max=160"`
	Description *string `json:"description,omitempty"`
	Position    int     `json:"position" binding:"min=0"`
}

type UpdateTopicRequest struct {
	Title       *string          `json:"title,omitempty" binding:"omitempty,notblank,max=160"`
	Description Nullable[string] `json:"description,omitempty"`
	Position    *int             `json:"position,omitempty" binding:"omitempty,min=0"`
	Status      *string          `json:"status,omitempty" binding:"omitempty,oneof=ACTIVE ARCHIVED"`
}

type CreateMaterialRequest struct {
	Title       string          `json:"title" binding:"required,notblank,max=160"`
	Description *string         `json:"description,omitempty"`
	ContentJSON json.RawMessage `json:"content_json,omitempty"`
	Position    int             `json:"position" binding:"min=0"`
}

type UpdateMaterialRequest struct {
	Title             *string          `json:"title,omitempty" binding:"omitempty,notblank,max=160"`
	Description       Nullable[string] `json:"description,omitempty"`
	ContentJSON       json.RawMessage  `json:"content_json,omitempty"`
	Position          *int             `json:"position,omitempty" binding:"omitempty,min=0"`
	PublicationStatus *string          `json:"publication_status,omitempty" binding:"omitempty,oneof=ARCHIVED"`
}

type PublishMaterialRequest struct {
	Publish bool `json:"publish"`
}

type ArchiveMaterialRequest struct {
	Archive bool `json:"archive"`
}
