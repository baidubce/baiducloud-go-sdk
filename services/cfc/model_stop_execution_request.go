package cfc

type StopExecutionRequest struct {
	FlowName      *string `json:"flowName,omitempty"`
	ExecutionName *string `json:"executionName,omitempty"`
}
