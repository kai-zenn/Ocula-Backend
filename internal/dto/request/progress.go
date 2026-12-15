package request

import "time"

type UpdateMaterialProgressRequest struct {
  Status     string     `json:"status" binding:"required,oneof=IN_PROGRESS COMPLETED"`
	AccessedAt *time.Time `json:"accessed_at,omitempty"`
}
