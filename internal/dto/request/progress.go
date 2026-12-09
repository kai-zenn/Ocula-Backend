package request

type UpdateMaterialProgressRequest struct {
	MaterialID string `json:"material_id"`
	Status     string `json:"status"`
}
