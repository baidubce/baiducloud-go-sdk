package nds

type CreateDiagnoseRequest struct {
	ClientToken        *string `json:"-"`
	ResourceInstanceId *string `json:"resourceInstanceId,omitempty"`
	ResourceType       *string `json:"resourceType,omitempty"`
	ResourceRegion     *string `json:"resourceRegion,omitempty"`
	Description        *string `json:"description,omitempty"`
}
