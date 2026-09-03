package cfc

type DescribeExecutionRequest struct {
	FlowName      *string `json:"-"`
	ExecutionName *string `json:"-"`
}
