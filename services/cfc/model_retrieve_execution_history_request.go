package cfc

type RetrieveExecutionHistoryRequest struct {
	FlowName      *string `json:"-"`
	ExecutionName *string `json:"-"`
	Limit         *int32  `json:"-"`
}
