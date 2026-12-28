package apm

type CreateDatasetRequest struct {
	Name        *string            `json:"name,omitempty"`
	Description *string            `json:"description,omitempty"`
	Pipeline    *CreatePipelineReq `json:"pipeline,omitempty"`
}
