package cfc

type StartExecutionRequest struct {
	FlowName      *string `json:"flowName,omitempty"`
	ExecutionName *string `json:"executionName,omitempty"`
	Input         *string `json:"input,omitempty"`
}
