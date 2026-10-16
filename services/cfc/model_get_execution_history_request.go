package cfc

type GetExecutionHistoryRequest struct {
	FlowName      *string `json:"-"`
	ExecutionName *string `json:"-"`
	Limit         *int32  `json:"-"`
}
