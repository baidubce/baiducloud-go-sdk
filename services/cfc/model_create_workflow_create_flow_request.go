package cfc

type CreateWorkflowCreateFlowRequest struct {
	Name        *string `json:"name,omitempty"`
	CfcType     *string `json:"type,omitempty"`
	Definition  *string `json:"definition,omitempty"`
	Description *string `json:"description,omitempty"`
}
