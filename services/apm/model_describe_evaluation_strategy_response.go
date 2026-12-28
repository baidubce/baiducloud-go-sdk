package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeEvaluationStrategyResponse struct {
	bce.BaseResponse
	Success          *bool                   `json:"success,omitempty"`
	Code             *string                 `json:"code,omitempty"`
	Message          *string                 `json:"message,omitempty"`
	RequestId        *string                 `json:"requestId,omitempty"`
	Id               *string                 `json:"id,omitempty"`
	Name             *string                 `json:"name,omitempty"`
	Description      *string                 `json:"description,omitempty"`
	CreatedTimestamp *string                 `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp *string                 `json:"updatedTimestamp,omitempty"`
	RunningRunCount  *int32                  `json:"runningRunCount,omitempty"`
	RunningRuns      []*EvalRunBrief         `json:"runningRuns,omitempty"`
	Datasource       *EvalDatasource         `json:"datasource,omitempty"`
	Evaluators       []*EvalEvaluatorBinding `json:"evaluators,omitempty"`
}
