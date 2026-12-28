package apm

type UpdatePipelineStateRequest struct {
	Id    *string `json:"id,omitempty"`
	State *string `json:"state,omitempty"`
}
